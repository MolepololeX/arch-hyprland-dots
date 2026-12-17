#
# ~/.bashrc
#

# If not running interactively, don't do anything
[[ $- != *i* ]] && return

PS1='[\u@\h \W]\$ '

alias ll='lsd -la'
alias l='lsd -a'
alias ls='lsd -a'
alias grep='grep --color=auto'
alias lg='lazygit'
alias machsgut='shutdown -h 0'
alias tt='. ~/.config/hypr/kittyOpacity.sh'
alias wer='wergefragthat'
alias t='tmux'
alias tn='tmux new -s default'
alias ta='tmux attach -t default'
alias less='less -r'
alias ys='baul'
alias yi='yay -S'

export DOTNET_ROOT="$HOME/tools/dotnet10"
export NIXPKGS_ALLOW_UNFREE=1
export CHROME_EXECUTABLE=google-chrome-stable

add_paths() {
  for d in "$@"; do
    [[ -d "$d" && ! "$PATH" =~ (^|:)$d(:|$) ]] && PATH="$PATH:$d"
  done
}
add_paths \
    /home/mlpx/.local/bin \
    /home/mlpx/go/bin \
    /home/mlpx/tools/flutter_3_47_6/flutter/bin \
    /home/mlpx/tools/dotnet10 \
    /home/mlpx/.dotnet/tools \
    /home/mlpx/colibri/c \
    /home/mlpx/tools \

add_wofi_desktop_files(){
  for d in "$@"; do
    [[ -d "$d" && ! "$XDG_DATA_DIRS" =~ (^|:)$d(:|$) ]] && XDG_DATA_DIRS="$XDG_DATA_DIRS:$d"
  done
}
add_wofi_desktop_files \
    /home/mlpx/.local/share/applications/wofi \

# export NVM_DIR="$HOME/.nvm"
# [ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"  # This loads nvm
# [ -s "$NVM_DIR/bash_completion" ] && \. "$NVM_DIR/bash_completion"  # This loads nvm bash_completion

eval "$(oh-my-posh init bash --config '~/.config/hypr/ohmyposh.json')"
neofetch

# Unity CLI
case ":${PATH}:" in *:"$HOME/.local/bin":*) ;; *) export PATH="$HOME/.local/bin:$PATH" ;; esac
