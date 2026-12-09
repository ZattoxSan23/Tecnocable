FROM ubuntu:22.04

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && apt-get install -y --no-install-recommends \
    acl bridge-utils ca-certificates curl fontconfig libasound2-plugins libcurl3-gnutls \
    libfontconfig1 libglib2.0-0 libjpeg-turbo8 libkf5itemmodels5 \
    libkf5kiowidgets5 libkchart2 libpixman-1-0 libsdl1.2debian \
    libsm6 libv4l-0 libx11-xcb1 libxcb-icccm4 libxcb-image0 \
    libxcb-randr0 libxcb-render-util0 libxcb-shape0 libxcb-xfixes0 \
    libxi6 openvpn unzip xz-utils \
    && rm -rf /var/lib/apt/lists/*

RUN printf 'pcm.!default { type pulse }\nctl.!default { type pulse }\n' > /etc/asound.conf

RUN apt-get update && apt-get install -y --no-install-recommends libgtk2.0-0 \
    && rm -rf /var/lib/apt/lists/*

RUN apt-get update && apt-get install -y --no-install-recommends libxtst6 xdotool x11-utils xvfb \
    && rm -rf /var/lib/apt/lists/*

RUN useradd --create-home --uid 1000 --shell /bin/bash tizen
USER tizen
WORKDIR /home/tizen
