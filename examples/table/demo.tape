# VHS script to generate the demo gif.

Output examples/table/demo.gif
Set Width 1000
Set Height 400
Set FontSize 18
Set Padding 20
# Set PlaybackSpeed 0.5
Set TypingSpeed 60ms

Hide
Type "./build/table"
Enter
Show
Sleep 2

Down@0.4s 3

Type "1"
Sleep 1
Type "2"
Sleep 1

Type "/"
Type "esp"
Sleep 2
Enter
Sleep 1

Sleep 1
