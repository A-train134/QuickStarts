package main
// import c "core:c"
// import gs "gameState"
import rl "vendor:raylib"
import wn "window"

VIRTUAL_WIDTH :: 640
VIRTUAL_HEIGHT :: 480
Program :: struct {
	window:                wn.Window,
	fps:                   i32,
	screen_render_texture: rl.RenderTexture,
	// game_state: gs.GameState,
}
initProgram :: proc(p: ^Program, wWidth, wHeight, target_fps: i32, title: cstring) {
	p.fps = target_fps
	//
	wn.init(&p.window, wWidth, wHeight, "HELP", {.WINDOW_RESIZABLE})
	rl.SetTargetFPS(p.fps)
	p.screen_render_texture = rl.LoadRenderTexture(VIRTUAL_WIDTH, VIRTUAL_HEIGHT)
	// gs.init(&p.game_state, p.window.width, p.window.height)
}
updateProgram :: proc(p: ^Program) {
	wn.updateWindow(&p.window)
	// gs.update(&p.game_state)
}
renderProgram :: proc(p: ^Program) {
	rl.BeginTextureMode(p.screen_render_texture)
	{
		rl.ClearBackground(rl.SKYBLUE)
		rl.DrawFPS(10, 10)
	}
	rl.EndTextureMode()
	rl.BeginDrawing()
	// rl.DrawTexture(p.screen_render_texture.texture, VIRTUAL_WIDTH, -VIRTUAL_HEIGHT, rl.WHITE)
	rl.ClearBackground(rl.BLACK)
	rl.DrawTexturePro(
		p.screen_render_texture.texture,
		{0, 0, VIRTUAL_WIDTH, -VIRTUAL_HEIGHT},
		{0, 0, f32(p.window.screen_width), f32(p.window.screen_height)},
		{0, 0},
		0,
		rl.WHITE,
	)
	// gs.render(&p.game_state)
	rl.EndDrawing()


}
main :: proc() {
	program: Program
	initProgram(&program, 600, 600, 60, "HELP")
	defer {
		rl.UnloadRenderTexture(program.screen_render_texture)
	}
	//
	for !rl.WindowShouldClose() {
		updateProgram(&program)
		renderProgram(&program)
	}
}
