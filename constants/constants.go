package constants

import "time"

const SCREEN_WIDTH = 64
const SCREEN_HEIGHT = 32
const SCREEN_MIDDLE_X = SCREEN_WIDTH / 2
const SCREEN_MIDDLE_Y = SCREEN_HEIGHT / 2

// Maximum frame rate for rendering, and the duration of a single frame at that rate.
const MAX_FPS = 60
const MAX_FRAME_DURATION = time.Second / MAX_FPS
