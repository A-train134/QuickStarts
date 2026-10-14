package window
// import c "core:c"
import rl "vendor:raylib"
//
init :: initWindow

Window :: struct {
	width:         i32,
	height:        i32,
	title:         cstring,
	flags:         rl.ConfigFlags,
	screen_width:  i32,
	screen_height: i32,
}

initWindow :: proc(w: ^Window, width: i32, height: i32, title: cstring, flags: rl.ConfigFlags) {
	w.width = width
	w.height = height
	w.flags = flags
	w.title = title
	w.screen_width = rl.GetScreenWidth()
	w.screen_height = rl.GetScreenHeight()
	//
	rl.SetConfigFlags(w.flags)
	rl.InitWindow(w.width, w.height, w.title)

}
updateWindow :: proc(w: ^Window) {
	if rl.IsWindowResized() {
		w.screen_width = rl.GetScreenWidth()
		w.screen_height = rl.GetScreenHeight()
	}
}
