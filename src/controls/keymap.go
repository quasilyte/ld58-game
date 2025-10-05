package controls

import (
	input "github.com/quasilyte/ebitengine-input"
)

const (
	ActionUnknown input.Action = iota

	ActionPanUp
	ActionPanDown
	ActionPanLeft
	ActionPanRight

	ActionClick
	ActionRightClick

	ActionConfirm
	ActionRestart

	ActionSkipLevel

	ActionBack
)

func DefaultKeymap() input.Keymap {
	return input.Keymap{
		ActionPanUp:    {input.KeyUp, input.KeyGamepadUp},
		ActionPanDown:  {input.KeyDown, input.KeyGamepadDown},
		ActionPanLeft:  {input.KeyLeft, input.KeyGamepadLeft},
		ActionPanRight: {input.KeyRight, input.KeyGamepadRight},

		ActionClick:      {input.KeyMouseLeft, input.KeyGamepadA},
		ActionRightClick: {input.KeyMouseRight, input.KeyGamepadB},

		ActionConfirm: {input.KeyEnter, input.KeySpace},
		ActionRestart: {input.KeyR},

		ActionSkipLevel: {input.KeyWithModifier(input.KeyQ, input.ModControl)},

		ActionBack: {input.KeyEscape, input.KeyGamepadBack},
	}
}
