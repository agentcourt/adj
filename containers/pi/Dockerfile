FROM debian:trixie-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl git nodejs npm openssl sudo \
    chromium fonts-liberation \
    ffmpeg file gnupg imagemagick jq libimage-exiftool-perl libxml2-utils \
    p7zip-full poppler-utils python3-pip python3-venv tesseract-ocr \
    tesseract-ocr-eng unzip && \
    rm -rf /var/lib/apt/lists/*

ARG PI_CODING_AGENT_PACKAGE=@earendil-works/pi-coding-agent@1.8.0
ARG PI_MCP_ADAPTER_PACKAGE=pi-mcp-adapter@7.0.1
ARG PLAYWRIGHT_MCP_PACKAGE=@playwright/mcp@0.0.87
ARG PI_WEB_ACCESS_TARBALL=https://registry.npmjs.org/pi-web-access/-/pi-web-access-0.48.0.tgz
ARG PI_WEB_ACCESS_SHA512=f7e0797b690bb4dd2a62cd8b67a0fcc8e23d4db8d04e77f800a38dfd0cb69ec784fff7c7ef5bbad0872e97a51aecfa7b479468d683c9a620ea754badef7d143a
RUN npm install -g node@22.19.0 && \
    node --version && \
    npm install -g "${PI_CODING_AGENT_PACKAGE}" && \
    npm install -g "${PLAYWRIGHT_MCP_PACKAGE}" && \
    npm install --prefix /opt/pi-extensions/pi-mcp-adapter "${PI_MCP_ADAPTER_PACKAGE}" --legacy-peer-deps && \
    curl -fsSL "${PI_WEB_ACCESS_TARBALL}" -o /tmp/pi-web-access.tgz && \
    printf '%s  %s\n' "${PI_WEB_ACCESS_SHA512}" /tmp/pi-web-access.tgz | sha512sum -c - && \
    npm install --prefix /opt/pi-extensions/pi-web-access /tmp/pi-web-access.tgz --legacy-peer-deps --ignore-scripts && \
    rm /tmp/pi-web-access.tgz && \
    chmod -R a+rX /opt/pi-extensions && \
    npm cache clean --force

RUN useradd -m user && echo 'user ALL=(ALL) NOPASSWD:ALL' > /etc/sudoers.d/user
USER user
WORKDIR /home/user/work
ENTRYPOINT ["pi"]
