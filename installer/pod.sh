$APP_DIR/$APP --welcome;
if [ "$#" -eq 1 ]
then
        ARGS=$(echo $1 | sed s,"pod://",, | awk '{gsub(/%20/,"\n")}1')
        $APP_DIR/$APP $ARGS
elif [ "$#" -ne 0 ]
then
        $APP_DIR/$APP $@;
fi
$SHELL
