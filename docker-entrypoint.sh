#!/bin/sh
# 容器入口：以 root 启动，修正挂载卷属主后降权到 appuser 运行服务。
#
# 为什么需要 root 启动：
#   /app/storage 是挂载卷，其属主取决于首次创建时的用户（可能是 nobody/root/宿主机用户）。
#   镜像内以非 root 的 appuser 运行，若卷属主不匹配则无法写入。这里先 chown 修正，
#   再降权到 appuser，保证任意挂载方式（命名卷/bind mount）都能正常写入。
set -e

# 修正数据目录属主（仅当以 root 运行时才需要）
if [ "$(id -u)" = "0" ]; then
    chown -R appuser:appgroup /app/storage
    # 降权到 appuser 后运行（setpriv 来自 util-linux，Debian slim 自带）
    exec setpriv --reuid=10001 --regid=10001 --init-groups "$@"
fi

# 非 root 启动（如 k8s 指定 runAsUser）则直接运行
exec "$@"