// 가짜 백엔드의 예시 파일 내용(촬영 손잡이 __dtFakeRich 일 때만 쓴다 — 편집 창·비교 창의 도움말 그림). 모두 지어낸 예시다.

export const DEMO_DEPLOY_SH = `#!/bin/bash
# deploy.sh — roll out a new release and restart the service
set -euo pipefail

APP_DIR="/srv/app"
RELEASE="\${1:-latest}"
KEEP=5

log() {
  echo "[$(date '+%H:%M:%S')] $*"
}

if [[ ! -d "$APP_DIR/releases/$RELEASE" ]]; then
  log "release not found: $RELEASE"
  exit 1
fi

log "switching current -> $RELEASE"
ln -sfn "$APP_DIR/releases/$RELEASE" "$APP_DIR/current"

for svc in app worker; do
  systemctl restart "$svc"
  systemctl is-active --quiet "$svc" || { log "$svc failed to start"; exit 2; }
done

# keep only the newest releases
ls -1dt "$APP_DIR"/releases/* | tail -n +$((KEEP + 1)) | xargs -r rm -rf
log "done"
`;

export const DEMO_NGINX_SERVER = `# nginx.conf — web-prod-01
user  nginx;
worker_processes  auto;

events {
    worker_connections  4096;
}

http {
    include       mime.types;
    sendfile      on;
    keepalive_timeout  65;
    gzip          on;

    upstream app {
        server 127.0.0.1:8080;
        server 127.0.0.1:8081;
    }

    server {
        listen       443 ssl http2;
        server_name  example.com;

        ssl_certificate      /etc/ssl/example.crt;
        ssl_certificate_key  /etc/ssl/example.key;

        location / {
            proxy_pass http://app;
            proxy_set_header Host $host;
            proxy_read_timeout 60s;
        }

        location /static/ {
            root /srv/app/current;
            expires 7d;
        }
    }
}
`;

export const DEMO_NGINX_LOCAL = `# nginx.conf — web-prod-01
user  nginx;
worker_processes  4;

events {
    worker_connections  1024;
}

http {
    include       mime.types;
    sendfile      on;
    keepalive_timeout  65;

    upstream app {
        server 127.0.0.1:8080;
    }

    server {
        listen       443 ssl;
        server_name  example.com;

        ssl_certificate      /etc/ssl/example.crt;
        ssl_certificate_key  /etc/ssl/example.key;

        location / {
            proxy_pass http://app;
            proxy_set_header Host $host;
            proxy_read_timeout 30s;
        }

        location /static/ {
            root /srv/app/current;
            expires 7d;
        }
    }
}
`;

export const DEMO_APP_CONF = `# app.conf
port = 8080
name = demo
workers = 4
log_level = info
`;

export const DEMO_RUN_SH_A = `#!/bin/sh
exec ./app --config app.conf --workers 4
`;

export const DEMO_RUN_SH_B = `#!/bin/sh
exec ./app --config app.conf --workers 2 --debug
`;

export const DEMO_SITE_CSS = `body {
  margin: 0;
  font-family: system-ui, sans-serif;
  color: #1f2933;
}

.header {
  display: flex;
  padding: 12px 24px;
  background: #0b5fff;
}
`;
