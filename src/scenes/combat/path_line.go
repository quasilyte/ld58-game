package combat

import (
	"strconv"

	graphics "github.com/quasilyte/ebitengine-graphics"
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/styles"
	"github.com/quasilyte/pathing"
)

type pathLine struct {
	world        *world
	lines        []*graphics.Line
	hoveredCoord pathing.GridCoord
	current      pathing.BuildPathResult
	pathOk       bool
	costLabel    *graphics.Label
}

func newPathLine(world *world) *pathLine {
	return &pathLine{world: world}
}

func (p *pathLine) Init(scene *gscene.Scene) {
	p.lines = make([]*graphics.Line, 15)
	for i := range p.lines {
		l := graphics.NewLine(gmath.Pos{}, gmath.Pos{})
		l.SetColorScale(styles.ImportantTextColor)
		p.lines[i] = l
		l.SetVisibility(false)
		scene.AddGraphics(l, 2)
	}

	p.costLabel = graphics.NewLabel(assets.FontTiny)
	p.costLabel.SetSize(30, 30)
	p.costLabel.SetAlignHorizontal(graphics.AlignHorizontalCenter)
	p.costLabel.SetAlignVertical(graphics.AlignVerticalCenter)
	p.costLabel.SetVisibility(false)
	scene.AddGraphics(p.costLabel, 2)
}

func (p *pathLine) Hide() {
	for _, l := range p.lines {
		l.SetVisibility(false)
	}
	p.costLabel.SetVisibility(false)
	p.pathOk = false
}

func (p *pathLine) ShowPath(path pathing.BuildPathResult, u *unitNode) {
	start := u.pos
	p.Hide()

	if path.Partial {
		return
	}

	p.current = path

	currentIndex := 0
	p.lines[0].SetVisibility(true)
	p.lines[0].BeginPos.Offset = start

	steps := path.Steps
	currentPos := start
	for steps.HasNext() {
		step := steps.Next()
		currentPos = movePos(currentPos, step)
		p.lines[currentIndex].EndPos.Offset = currentPos
		p.lines[currentIndex].SetVisibility(true)
		p.lines[currentIndex+1].BeginPos.Offset = currentPos
		if currentIndex+2 >= len(p.lines) {
			break
		}
		currentIndex++
	}

	p.costLabel.Pos.Offset = currentPos
	p.pathOk = path.Cost <= u.data.MovesLeft && !p.current.Partial
	if path.Cost > u.data.MovesLeft {
		p.costLabel.SetColorScale(styles.RedTextColor)
	} else {
		p.costLabel.SetColorScale(lockedColor)
	}
	p.costLabel.SetText(strconv.Itoa(path.Cost) + "/" + strconv.Itoa(u.data.MovesLeft))
	p.costLabel.SetVisibility(true)
}

func (p *pathLine) Update(delta float64) {}

func (p *pathLine) IsDisposed() bool {
	return false
}
