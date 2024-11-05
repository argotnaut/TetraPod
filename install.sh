APP="pod"
SHORTCUT_DIR="/usr/share/applications/$APP"
APP_DIR="$HOME/bin/$APP"
CONFIG_DIR="$HOME/.$APP"
ICON_FILE="$APP.png"
SHORTCUT_FILE="$APP.desktop"
CALLER_SCRIPT="$APP.sh"

INPUT_FILE=""

usage()
{
  echo "Usage: install.sh [path] [ -i | --input [path] - Uses the file at the given path as the binary to install ]
                If no flags or arguments are provided, the script will attempt to build the
                ada binary from the source in the current directory"
  exit 2
}

while getopts i: opts; do
    case ${opts} in
        i | input) INPUT_FILE=${OPTARG} ;;
        *) usage
    esac
done

# build the binary or get it from the provided path
if [[ -f $1 ]]; then
    INPUT_FILE=$1
fi
if [[ -f $INPUT_FILE && ! -z $INPUT_FILE ]]; then
    echo "Installing $APP from $INPUT_FILE"
    cp $INPUT_FILE ./installer/$APP
    cd installer
else
    cd installer
    echo "Attempting to build and install from source"
    go build ..
    sudo chmod +x ./$APP
fi

# create the install directories if they don't already exist
if [ ! -d $SHORTCUT_DIR ]; then
    sudo mkdir -p $SHORTCUT_DIR
fi
if [ ! -d $APP_DIR ]; then
    sudo mkdir -p $APP_DIR
fi
if [ ! -d $CONFIG_DIR ]; then
    sudo mkdir -p $CONFIG_DIR
fi

# check that all the necessary files exist
for file in $ICON_FILE $SHORTCUT_FILE $APP; do
    if [ ! -f $file ]; then
        echo "Wasn't able to find $file. Is this script being run from the right directory?"
        exit 1
    fi
done

# move the shortcut, icon, and app binary into their respective directories
sudo cp $SHORTCUT_FILE $SHORTCUT_DIR
sudo cp $ICON_FILE $SHORTCUT_DIR
sudo mv $APP $APP_DIR

# make a link in a $PATH directory to the app binary
if [ ! -f "/usr/local/bin/$APP" ]; then
    sudo ln -s $APP_DIR/$APP /usr/local/bin/$APP
fi

# copy over the script that the .desktop file calls to open a new terminal and run the app
sudo cp $CALLER_SCRIPT $APP_DIR
# prepend the propper declarations at the top of the script to point to this app's directories/binary
sudo sed -i "1s,^,APP_DIR='$APP_DIR'\nAPP='$APP'\n," $APP_DIR/$CALLER_SCRIPT
sudo chmod +x $APP_DIR/$CALLER_SCRIPT

# generate the .desktop file and put it in the correct directory
sed "s,APP_DIR,$APP_DIR,g; s,SHORTCUT_DIR,$SHORTCUT_DIR,g;" $SHORTCUT_FILE | sudo tee "$SHORTCUT_DIR/$SHORTCUT_FILE" > /dev/null
sudo chmod +x $SHORTCUT_DIR/$SHORTCUT_FILE
# update the list of application icons
sudo update-desktop-database

# Generate the completions and append them to the correct file
ALIAS_CODE='"\n\tif [[ ! -z ${lastParam} && ${lastParam:0:1} == \"@\" ]]; then\n\t\t__${APP}_debug \"Setting alias completions\"\n\t\tout=$(${APP} alias list -k)\n\tfi\n"'
if [ -x "$(which zsh)" ]; then
    SEARCH_TERM="completion output: \\$\{out\}"
    COMPLETION_CODE=$($APP completion zsh)
    echo "$COMPLETION_CODE" | awk "/$SEARCH_TERM/ { printf \"\n%s\", $ALIAS_CODE; }{ printf \"\n%s\", \$0; }" > ~/.oh-my-zsh/completions/_$APP
else
    SEARCH_TERM="The completion directive is: \\$\{directive\}"
    COMPLETION_CODE=$($APP completion bash)
    echo "$COMPLETION_CODE" | awk "/$SEARCH_TERM/ { printf \"\n%s\", $ALIAS_CODE; }{ printf \"\n%s\", \$0; }" >> ~/.bash_completion
fi
    

echo "Install complete"
