Require go
Set Shell "bash"
Set FontSize 18
Set Width 1080
Set Height 640
Set Padding 24
Set Framerate 24
Set Theme "nord"

Hide
Type "NO_COLOR=0 COLORTERM=truecolor go run ."
Enter
Wait+Screen@10s /どっちで/
Show
Sleep 650ms
Enter
Sleep 500ms
