APP="pod"
SHORTCUT_DIR="/usr/share/applications/$APP"
APP_DIR="$HOME/bin/$APP"
ICON_FILE="$APP.png"
SHORTCUT_FILE="$APP.desktop"
CALLER_SCRIPT="$APP.sh"

sudo rm $SHORTCUT_DIR/$SHORTCUT_FILE
sudo rm $SHORTCUT_DIR/$ICON_FILE
sudo rm $APP_DIR/$APP
sudo rm $APP_DIR/$CALLER_SCRIPT
sudo rm /usr/local/bin/$APP
sudo rm -rf $SHORTCUT_DIR

# if [ -x "$(which zsh)" ]; then
#     sudo rm ~/.oh-my-zsh/completions/_$APP
# else
#     sudo rm ~/.bash_completion
# fi
