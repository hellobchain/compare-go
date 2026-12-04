# syntax=docker/dockerfile:1
# ==========================================================================
# compare-go 合同比对服务镜像（多阶段构建，尽量小）
#
# 运行时依赖：
#   - Go 编译产物（CGO_ENABLED=0 静态链接，无需 libc）
#   - Python 3 + pypdfium2（解析/渲染 PDF）
#   - LibreOffice headless（Linux 容器内无 Word，作为 .doc/.docx → PDF 首选）
#   - 中文字体 simhei.ttf + frontend 静态资源
# ==========================================================================

# ---- Stage 1：构建 Go 二进制（静态，最小体积） ----
FROM golang:1.26-bookworm AS gobuild
# 使用国内 Go 代理，避免容器内访问 proxy.golang.org 超时/被拒
ENV GOPROXY=https://goproxy.cn,direct
WORKDIR /src
# 先拷贝依赖清单，利用 Docker 层缓存复用模块下载
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
# 静态编译：CGO_ENABLED=0 + 裁剪符号，得到单一可执行文件
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/compare-server ./cmd/server

# ---- Stage 2：安装 Python 依赖到独立目录（便于拷入精简镜像） ----
FROM python:3.14-slim AS pybuild

# libreoffice 用不到 win32com/docx2pdf；pypdfium2 提供 PDF 解析与渲染（含 Pillow）
RUN python3 -m pip install --no-cache-dir --target=/opt/pydeps \
        pypdfium2 pillow lxml python-docx

# ---- Stage 3：最终精简运行镜像 ----
FROM python:3.14-slim AS runtime

ENV PYTHON_CMD=python3 \
    APP_ROOT=/app \
    DEBIAN_FRONTEND=noninteractive \
    PYTHONPATH=/opt/pydeps \
    PATH="/opt/pydeps:$PATH"

# LibreOffice headless：仅装 writer（含 core），去注释与多余组件，装后清理 apt 缓存。
# fonts-noto-cjk 提供中文字体，否则 LibreOffice 转 PDF 时中文无法渲染会直接丢失。
RUN sed -i 's@deb.debian.org@mirrors.aliyun.com@g' /etc/apt/sources.list.d/debian.sources 2>/dev/null || \
    sed -i 's@deb.debian.org@mirrors.aliyun.com@g' /etc/apt/sources.list && \
    apt-get update \
 && apt-get install -y --no-install-recommends \
        libreoffice-writer \
        fonts-noto-cjk \
        fonts-dejavu \
        ca-certificates \
 && rm -rf /var/lib/apt/lists/* /usr/share/doc /usr/share/man /usr/share/lintian

# 创建专用非 root 用户 appuser（固定 UID/GID，便于外部以任意方式映射/调试）。
# 以非 root 运行可降低安全风险；主机的挂载卷如需写入可显式 chown -R 10001:10001。
RUN groupadd --gid 10001 appgroup \
 && useradd --uid 10001 --gid 10001 --create-home --home-dir /home/appuser appuser

WORKDIR /app

# 拷入 Go 静态二进制
COPY --from=gobuild /out/compare-server /app/compare-server
# 拷入 Python 依赖
COPY --from=pybuild /opt/pydeps /opt/pydeps
# 拷入解析/转换脚本、前端静态资源、中文字体
COPY scripts ./scripts
COPY frontend ./frontend
COPY fonts ./fonts

# 任务数据目录（页面图 + result.json）持久化，需可写。
# 脚本/字体只读；storage 归 appuser 所有。LibreOffice 运行时 profile 写入系统临时目录（Go 侧已处理）。
RUN mkdir -p /app/storage \
 && chown -R appuser:appgroup /app/storage \
 && chown -R appuser:appgroup /app/fonts /app/scripts /app/frontend
VOLUME ["/app/storage"]

# 入口脚本：以 root 启动修正卷属主后降权到 appuser（兼容命名卷/bind mount 任意属主）
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh

EXPOSE 8000

ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["/app/compare-server"]