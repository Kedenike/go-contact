alias ..='cd ../'
alias ...='cd ../../'
alias ....='cd ../../../'

alias c='clear'

alias l='ls -a --color'
alias ll='ls -alh --color'
alias lt='ls -alhR --color'

alias vim='nvim'

# Gitのコマンド補完を有効化
source /usr/share/bash-completion/completions/git

# 参考: https://starship.rs/
eval "$(starship init bash)"
