package main
// import c "core:c"
import ac "accumulator"
import "core:fmt"
import "core:time"
import gs "gameState"
import rl "vendor:raylib"
import wn "window"


VIRTUAL_WIDTH :: 640 //1920
VIRTUAL_HEIGHT :: 480 //1080
Program :: struct {
	window:         wn.Window,
	render_texture: rl.RenderTexture,
	accumulator:    ac.Accumulator,
	target_fps:     i32,
	game_state:     gs.GameState,
	game_running:   bool,
	game_ended:     bool,
	game_score:     i32,
}
initProgram :: proc(p: ^Program, wWidth, wHeight, target_fps: i32, title: cstring) {
	p.target_fps = target_fps
	//
	wn.init(&p.window, wWidth, wHeight, "HELP", {.WINDOW_RESIZABLE})
	// rl.SetTargetFPS(p.target_fps)
	// gs.init(&p.game_state, p.window.width, p.window.height)
	gs.init(&p.game_state, VIRTUAL_WIDTH, VIRTUAL_HEIGHT)
	p.game_running = false
	p.game_ended = false
	p.render_texture = rl.LoadRenderTexture(VIRTUAL_WIDTH, VIRTUAL_HEIGHT)
}
updateProgram :: proc(p: ^Program, dt: time.Duration) {
	if rl.IsWindowResized() {
		p.window.width = rl.GetScreenWidth()
		p.window.height = rl.GetScreenHeight()

	}
	if p.game_running {
		p.game_running, p.game_ended, p.game_score = gs.update(
			&p.game_state,
			{f32(p.window.width), f32(p.window.height)},
			{VIRTUAL_WIDTH, VIRTUAL_HEIGHT},
			dt,
		)
	} else if p.game_ended {

	} else {
		if rl.IsKeyPressed(.ENTER) {
			p.game_running = true
		}

	}
}
renderProgram :: proc(p: ^Program) {
	rl.BeginTextureMode(p.render_texture)
	rl.BeginMode2D(p.game_state.camera2D)
	{
		rl.ClearBackground(rl.SKYBLUE)
		if p.game_running {
			gs.render(p.game_state)

		} else if p.game_ended {
			rl.DrawText(
				rl.TextFormat("GAME ENDED\nScore: %d", p.game_score),
				p.window.width / 2,
				p.window.height / 2,
				20,
				rl.BLACK,
			)
		} else {
			rl.DrawText(
				rl.TextFormat("Press ENTER to Start"),
				(p.window.width / 2),
				(p.window.height / 2),
				20,
				rl.BLACK,
			)

		}
		//
		rl.DrawFPS(10, 10)
		rl.DrawText(rl.TextFormat("%d", rl.GetFPS()), 100, 10, 20, rl.BLACK)
		rl.EndMode2D()
	}

	rl.EndTextureMode()
	//
	rl.BeginDrawing()
	rl.ClearBackground(rl.BLACK)
	rl.DrawTexturePro(
		p.render_texture.texture,
		{0, 0, VIRTUAL_WIDTH, -VIRTUAL_HEIGHT},
		{0, 0, f32(p.window.width), f32(-p.window.height)},
		{0, 0},
		0,
		rl.WHITE,
	)
	//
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
