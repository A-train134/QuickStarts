package main
// import c "core:c"
import ac "accumulator"
import "core:fmt"
import "core:time"
import gs "gameState"
import rl "vendor:raylib"
import wn "window"

VIRTUAL_WIDTH :: 640
VIRTUAL_HEIGHT :: 480
Program :: struct {
	window:                    wn.Window,
	render_texture: rl.RenderTexture,
	accumulator:    ac.Accumulator,
	target_fps:                i32,
	screen_render_texture: rl.RenderTexture,
	// game_state:     gs.GameState,
	game_running:   bool,
	game_ended:     bool,
	game_score:     i32,
}
initProgram :: proc(p: ^Program, wWidth, wHeight, target_fps: i32, title: cstring) {
	p.target_fps = target_fps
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
	program.accumulator = ac.init(ac.FIXED_DELTA_TIME_NSEC)
	initProgram(&program, 640, 480, 60, "HELP")
	defer {
		rl.CloseWindow()
		rl.UnloadRenderTexture(program.render_texture)
	}
	//
	for !rl.WindowShouldClose() {
		ac.outerUpdate(&program.accumulator)
		for program.accumulator.time_accumulator >= program.accumulator.fixed_delta_time {
			// updateProgram(&program, time.Duration(program.accumulator.fixed_delta_time))
			updateProgram(&program, program.accumulator.delta_time)
			program.accumulator.time_accumulator -= program.accumulator.fixed_delta_time
		}
		renderProgram(&program)
		ac.limitFPS(program.accumulator)
	}
}
