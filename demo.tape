# Record with scripts/record-demo.sh using the current tmux sessions.

Output assets/demo.gif

Set FontSize 15
Set Width 1400
Set Height 800
Set Framerate 20
Set Theme "Catppuccin Mocha"

Type "mux"
Enter
Sleep 3s
Screenshot assets/screenshot.png

# Browse sessions and change the sort order.
Down
Sleep 1s
Down
Sleep 1s
Type "s"
Sleep 1s

# Adjust the width of the session list.
Type "+"
Sleep 500ms
Type "+"
Sleep 1s
Type "-"
Sleep 1s

# Filter sessions, then return to the full list.
Type "/"
Sleep 300ms
Type "library"
Sleep 2s
Escape
Sleep 1s
Escape
Sleep 1s

Type "q"
Sleep 500ms
