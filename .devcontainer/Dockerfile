FROM golang:1.24.5-bookworm
ENV LANG C.UTF-8

RUN apt-get update -qy && apt-get upgrade -qy && \
  apt-get install -qy jq less man neovim ripgrep tmux tree xq yq

RUN curl -sS https://atlasgo.sh | sh -s -- --yes
RUN curl -sS https://starship.rs/install.sh | sh -s -- --yes
RUN mkdir -p ~/.config && starship preset bracketed-segments -o ~/.config/starship.toml
