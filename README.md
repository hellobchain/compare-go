# compare-go

合同比对服务（Go + Gin），复刻自 Python 版 `D:\code\python\compare`。

上传「标准文档」与「比对文档」（PDF / Word 任意组合），服务端解析比对，前端左右并排页面图 + 差异高亮 + 差异列表，支持筛选、双向定位、忽略、导出。

## 技术栈

- 后端：Go + [Gin](https://github.com/gin-gonic/gin)
- PDF 解析/页面图渲染：Python 外部进程 [pypdfium2](https://github.com/pypdfium2-team/pypdfium2)
- Word → PDF：Windows 本机走 Word COM，容器/Linux 走 LibreOffice headless
- 比对引擎：`go-difflib`（SequenceMatcher 移植），行级 + 词元级细分
- 导出：Excelize（xlsx）、godocx（docx）、fpdf（pdf）
- 前端：纯原生 HTML/CSS/JS（零构建）

## 目录结构

```
cmd/server       入口（Gin 服务，:8000）
internal/config  配置：目录、限制、PYTHON_CMD
internal/converter  文档解析管线（PDF/Word）
internal/differ  比对引擎
internal/handler Gin 路由 + API
internal/store   任务落盘存储
internal/exporter   Excel/Word/PDF 导出
internal/samples 样例生成
scripts/*.py     pypdfium2 解析、Word 转换、docx 提取
frontend         前端静态资源
fonts            simhei.ttf（中文字体）
storage/tasks    任务数据（result.json + 页面图，运行时生成）
```

## 本地运行（Windows）

依赖：Go 1.26+、Python 3 + `pypdfium2 pillow lxml python-docx`、本地 Microsoft Word（富版式 Word 可选）、字体 `fonts/simhei.ttf`。

```bash
# 安装 Python 依赖
python -m pip install pypdfium2 pillow lxml python-docx

# 启动
go run ./cmd/server
# 页面：http://localhost:8000/
```

若 Python 命令不是 `python`，用环境变量指定：

```bash
$env:PYTHON_CMD="python3"
go run ./cmd/server
```

## Docker 运行（推荐，尽量小镜像）

多阶段构建：Go 静态二进制 + Python slim + LibreOffice headless（容器内 .doc/.docx 首选）。

```bash
# 方式一：compose（自动建镜像 + 持久卷）
docker compose up -d --build

# 方式二：纯 docker
docker build -t compare-go .
docker run -d -p 8000:8000 \
  -v compare-storage:/app/storage \
  --name compare-go compare-go

# 打开 http://localhost:8000/
```

说明：
- 需 **Linux 容器**（Docker Desktop 请切 Linux mode）。
- `PYTHON_CMD` 已在镜像内设为 `python3`，并配好 `PYTHONPATH`。
- 数据目录 `/app/storage` 通过卷持久化，容器重建不丢比对结果。
- 容器以非 root「nobody」运行；`/app/storage` 已在镜像内授权可写。

如需映射自定义端口：

```bash
docker run -d -p 9999:8000 -v compare-storage:/app/storage --name compare-go compare-go
# http://localhost:9999/
```

## API 契约

所有接口前缀 `/api/contracts/v1`：

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/createTask` | 上传两个文件生成任务 |
| GET  | `/getTask?task_id=` | 查询比对结果（diffs + similarity + counts） |
| POST | `/ignoreDiff` | 忽略/恢复某条差异 |
| GET  | `/exportReport?task_id=&fmt=` | 导出 excel / word / pdf |
| GET  | `/pageImage?task_id=&doc=&page=` | 任务页面图 |
| GET  | `/samples/list` | 样例列表 |
| POST | `/samples/create?kind=pdf\|docx\|mixed` | 生成样例对比对 |

另：`/` 上传页、`/robot/contract?task_id=` 结果页、`/health`、`/static`。

## 限制

- 单文件 ≤ 20MB，页数 ≤ 100。
- 支持 `.pdf` / `.docx` / `.doc`。
- Windows 本机 Word COM → LibreOffice → 简易布局三级降级；容器内 Word COM 不可用，走 LibreOffice → 简易布局。