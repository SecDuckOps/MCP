FROM golang:1.25-bookworm AS server-builder

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/duckops-server ./cmd/duckops-server

FROM golang:1.25-bookworm AS go-tool-builder

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

ARG GOBUSTER_VERSION=v3.6.0
ARG GITLEAKS_VERSION=v8.18.4
ARG TFSEC_VERSION=v1.28.14

ENV CGO_ENABLED=0 \
    GOBIN=/out

RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates git curl && \
    rm -rf /var/lib/apt/lists/*

RUN mkdir -p /out && \
    go install -trimpath -ldflags="-s -w" github.com/OJ/gobuster/v3@${GOBUSTER_VERSION} && \
    go install -trimpath -ldflags="-s -w" github.com/zricethezav/gitleaks/v8@${GITLEAKS_VERSION} && \
    go install -trimpath -ldflags="-s -w" github.com/aquasecurity/tfsec/cmd/tfsec@${TFSEC_VERSION} && \
    go install -trimpath -ldflags="-s -w" github.com/securego/gosec/v2/cmd/gosec@latest && \
    curl -sSfL https://raw.githubusercontent.com/anchore/syft/main/install.sh | sh -s -- -b /out

FROM debian:bookworm-slim AS cert-builder

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates openssl && \
    rm -rf /var/lib/apt/lists/*

RUN mkdir -p /out && \
    openssl ecparam -name prime256v1 -genkey -noout -out /out/ca.key && \
    openssl req -x509 -new -key /out/ca.key -out /out/ca.crt -days 3650 \
    -subj "/C=US/ST=CA/O=DuckOps/CN=DuckOps Testing Root CA" \
    -addext "basicConstraints=critical,CA:TRUE" \
    -addext "keyUsage=critical,digitalSignature,keyEncipherment,keyCertSign" && \
    openssl pkcs12 -export -out /out/ca.p12 -inkey /out/ca.key -in /out/ca.crt \
    -passout pass:"" -name "DuckOps Testing Root CA" && \
    chmod 644 /out/ca.crt && \
    chmod 600 /out/ca.key /out/ca.p12

FROM debian:bookworm-slim AS extras-builder

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

RUN apt-get update && \
    apt-get install -y --no-install-recommends python3 python3-venv git && \
    python3 -m venv /opt/checkov-venv && \
    /opt/checkov-venv/bin/pip install --no-cache-dir checkov && \
    git clone --depth 1 https://github.com/docker/docker-bench-security.git /opt/docker-bench-security && \
    rm -rf /opt/docker-bench-security/.git

FROM duckops-mcp-server:seed AS tools-source

FROM debian:bookworm-slim

LABEL description="DuckOps MCP SSDLC Environment"

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

ENV DEBIAN_FRONTEND=noninteractive \
    DUCKOPS_CACHE_DIR=/var/lib/duckops \
    DUCKOPS_RUNTIME_HOME=/var/lib/duckops/home \
    HOME=/var/lib/duckops/home \
    XDG_CACHE_HOME=/var/lib/duckops/xdg-cache \
    XDG_CONFIG_HOME=/var/lib/duckops/xdg-config \
    TRIVY_CACHE_DIR=/var/lib/duckops/trivy \
    SEMGREP_SEND_METRICS=off \
    REQUESTS_CA_BUNDLE=/etc/ssl/certs/ca-certificates.crt \
    SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt \
    PATH=/app/venv/bin:/home/duckops/.local/bin:/home/duckops/.npm-global/bin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    adduser \
    bash \
    ca-certificates \
    curl \
    git \
    jq \
    libcap2-bin \
    libpcap0.8 \
    libnss3-tools \
    nodejs \
    nmap \
    python3 \
    sqlmap \
    wapiti && \
    adduser --uid 1000 --disabled-password --gecos "" duckops && \
    mkdir -p \
    /app/certs \
    /home/duckops/.local/bin \
    /home/duckops/.local/pipx/venvs \
    /home/duckops/.npm-global/bin \
    /home/duckops/.npm-global/lib/node_modules \
    /home/duckops/tools \
    /opt/nuclei-templates \
    /var/lib/duckops \
    /workspace && \
    chown -R duckops:duckops /home/duckops /var/lib/duckops /workspace && \
    setcap cap_net_raw,cap_net_admin,cap_net_bind_service+eip /usr/bin/nmap && \
    apt-get purge -y --auto-remove libcap2-bin && \
    rm -rf /var/lib/apt/lists/*

COPY --from=server-builder /out/duckops-server /usr/local/bin/duckops-server

COPY --from=go-tool-builder /out/gobuster /usr/local/bin/gobuster
COPY --from=go-tool-builder /out/gitleaks /usr/local/bin/gitleaks
COPY --from=go-tool-builder /out/tfsec /usr/local/bin/tfsec
COPY --from=go-tool-builder /out/gosec /usr/local/bin/gosec
COPY --from=go-tool-builder /out/syft /usr/local/bin/syft

COPY --from=tools-source /home/duckops/go/bin/httpx /usr/local/bin/httpx
COPY --from=tools-source /home/duckops/go/bin/katana /usr/local/bin/katana
COPY --from=tools-source /home/duckops/go/bin/nuclei /usr/local/bin/nuclei
COPY --from=tools-source /home/duckops/go/bin/subfinder /usr/local/bin/subfinder
COPY --from=tools-source /home/duckops/go/bin/naabu /usr/local/bin/naabu
COPY --from=tools-source /home/duckops/go/bin/ffuf /usr/local/bin/ffuf

COPY --from=tools-source /usr/local/bin/caido-cli /usr/local/bin/caido-cli
COPY --from=tools-source /usr/local/bin/trivy /usr/local/bin/trivy
COPY --from=tools-source /usr/local/bin/trufflehog /usr/local/bin/trufflehog

COPY --chown=duckops:duckops --from=cert-builder /out/ca.crt /app/certs/ca.crt
COPY --chown=duckops:duckops --from=cert-builder /out/ca.key /app/certs/ca.key
COPY --chown=duckops:duckops --from=cert-builder /out/ca.p12 /app/certs/ca.p12

COPY --chown=duckops:duckops --from=tools-source /home/duckops/.local/pipx/venvs/arjun /home/duckops/.local/pipx/venvs/arjun
COPY --chown=duckops:duckops --from=tools-source /home/duckops/.local/pipx/venvs/bandit /home/duckops/.local/pipx/venvs/bandit
COPY --chown=duckops:duckops --from=tools-source /home/duckops/.local/pipx/venvs/semgrep /home/duckops/.local/pipx/venvs/semgrep

COPY --chown=duckops:duckops --from=tools-source /home/duckops/.npm-global/lib/node_modules/eslint /home/duckops/.npm-global/lib/node_modules/eslint
COPY --chown=duckops:duckops --from=tools-source /home/duckops/.npm-global/lib/node_modules/retire /home/duckops/.npm-global/lib/node_modules/retire

COPY --chown=duckops:duckops --from=tools-source /home/duckops/tools/jwt_tool /home/duckops/tools/jwt_tool
COPY --chown=duckops:duckops --from=tools-source /app/venv /app/venv
COPY --chown=duckops:duckops --from=tools-source /home/duckops/nuclei-templates /opt/nuclei-templates

COPY --chown=duckops:duckops --from=extras-builder /opt/checkov-venv /opt/checkov-venv
COPY --chown=duckops:duckops --from=extras-builder /opt/docker-bench-security /opt/docker-bench-security

RUN cp /app/certs/ca.crt /usr/local/share/ca-certificates/duckops-ca.crt && \
    update-ca-certificates && \
    ln -sf /opt/checkov-venv/bin/checkov /usr/local/bin/checkov && \
    ln -sf /opt/docker-bench-security/docker-bench-security.sh /usr/local/bin/docker-bench-security && \
    ln -sf /home/duckops/.local/pipx/venvs/arjun/bin/arjun /usr/local/bin/arjun && \
    ln -sf /home/duckops/.local/pipx/venvs/bandit/bin/bandit /usr/local/bin/bandit && \
    ln -sf /home/duckops/.local/pipx/venvs/semgrep/bin/semgrep /usr/local/bin/semgrep && \
    ln -sf /home/duckops/.npm-global/lib/node_modules/eslint/bin/eslint.js /home/duckops/.npm-global/bin/eslint && \
    ln -sf /home/duckops/.npm-global/lib/node_modules/retire/lib/cli.js /home/duckops/.npm-global/bin/retire && \
    ln -sf /home/duckops/tools/jwt_tool/jwt_tool.py /usr/local/bin/jwt_tool && \
    chmod 644 /app/certs/ca.crt && \
    chmod 600 /app/certs/ca.key /app/certs/ca.p12

COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN sed -i 's/\r$//' /usr/local/bin/docker-entrypoint.sh && \
    chmod +x /usr/local/bin/docker-entrypoint.sh

USER duckops
WORKDIR /workspace
ENTRYPOINT ["docker-entrypoint.sh"]
