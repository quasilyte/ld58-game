package combat

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	graphics "github.com/quasilyte/ebitengine-graphics"
	"github.com/quasilyte/gmath"
	"github.com/quasilyte/gscene"
	"github.com/quasilyte/gsignal"
	"github.com/quasilyte/gslices"
	"github.com/quasilyte/ld58-game/src/assets"
	"github.com/quasilyte/ld58-game/src/controls"
	"github.com/quasilyte/ld58-game/src/dat"
	"github.com/quasilyte/ld58-game/src/game"
	"github.com/quasilyte/ld58-game/src/gui"
	"github.com/quasilyte/ld58-game/src/styles"
	"github.com/quasilyte/pathing"
)

type Controller struct {
	scene    *gscene.Scene
	back     gscene.Controller
	template *dat.CombatTemplate
	world    *world

	selectedUnit *unitNode

	spawnTurnCounter int
	spawnable        map[int][]string

	computer *computer

	victory         bool
	transition      bool
	transitionDelay float64

	initialized bool
	innerPanel  *widget.Container

	actionCols    *widget.Container
	actionButtons []*widget.Button
	waitButton    *widget.Button

	tooltipArea     *widget.Window
	tooltipContents *widget.Container

	debug      bool
	debugRects [][]*graphics.Rect

	waitingProjectile bool

	movingUnit             *unitNode
	movementProgressScaler float64
	movementSteps          pathing.GridPath
	movementStepProgress   float64
	movementNextPos        gmath.Vec
}

type ControllerConfig struct {
	Back     gscene.Controller
	Template *dat.CombatTemplate
}

func NewController(config ControllerConfig) *Controller {
	return &Controller{
		back:     config.Back,
		template: config.Template,
		// debug:    true,
	}
}

func (c *Controller) Init(ctx gscene.InitContext) {
	c.spawnable = make(map[int][]string)
	for turn, list := range c.template.Spawnable {
		c.spawnable[turn] = gslices.Clone(list)
	}

	layers := []graphics.SceneLayerDrawer{
		graphics.NewStaticLayer(), // UI layer
		graphics.NewLayer(),
		graphics.NewLayer(),
		graphics.NewLayer(),
		graphics.NewLayer(), // World UI
	}
	drawer := graphics.NewSceneDrawer(layers)
	ctx.SetDrawer(drawer)

	c.scene = ctx.Scene

	c.world = &world{
		scene: c.scene,
	}

	c.world.player = newPlayer(c.world)
	c.world.player.EventMoveRequest.Connect(nil, func(arg moveRequest) {
		c.onUnitMoveRequest(arg.Unit, arg.Path)
	})
	c.world.player.EventUnitSelected.Connect(nil, func(arg *unitNode) {
		c.onUnitSelected(arg)
	})
	c.world.player.EventUnitWait.Connect(nil, func(arg *unitNode) {
		c.onUnitWait(arg)
	})
	c.world.player.EventUnitHover.Connect(nil, func(arg *unitNode) {
		c.onUnitHover(arg)
	})
	c.world.player.EventUnitAttackRequest.Connect(nil, func(arg attackRequest) {
		c.onUnitAttackRequest(arg.Attacker, arg.Defender)
	})

	c.computer = newComputer(c.world)
	c.computer.Init()
	c.computer.EventUnitWait.Connect(nil, func(arg *unitNode) {
		c.onUnitWait(arg)
	})
	c.computer.EventMoveRequest.Connect(nil, func(arg moveRequest) {
		c.onUnitMoveRequest(arg.Unit, arg.Path)
	})
	c.computer.EventUnitAttackRequest.Connect(nil, func(arg attackRequest) {
		c.onUnitAttackRequest(arg.Attacker, arg.Defender)
	})

	c.initUI()
}

func (c *Controller) initUI() {
	numRows := len(c.template.Map)
	numCols := len(c.template.Map[0])
	width := numCols * 30
	height := numRows * 30

	topRows := game.G.UI.NewTopLevelGridRows()

	anchor := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	panel := game.G.UI.NewPanel(gui.PanelConfig{
		MinWidth:  width + 32,
		MinHeight: height + 32,
	})
	anchor.AddChild(panel)
	innerPanel := game.G.UI.NewPanel(gui.PanelConfig{
		MinWidth:  width + 8,
		MinHeight: height + 8,
		LayoutData: widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionCenter,
			VerticalPosition:   widget.AnchorLayoutPositionCenter,
			Padding:            widget.Insets{Top: 6},
		},
	})
	c.innerPanel = innerPanel
	panel.AddChild(innerPanel)
	topRows.AddChild(anchor)

	actionPanel := game.G.UI.NewPanel(gui.PanelConfig{})
	topRows.AddChild(actionPanel)

	c.actionCols = game.G.UI.NewHRowGridContainer(gui.HRowGridContainerConfig{
		Columns:    4,
		ColSpacing: 8,
	})
	actionPanel.AddChild(c.actionCols)
	{
		b := game.G.UI.NewIconButton(gui.IconButtonConfig{
			Icon: game.G.Loader.LoadImage(assets.ImageActionWait).Data,
			Tooltip: game.G.UI.SimpleTooltip(strings.Join([]string{
				"Wait action [ENTER] or [SPACE]",
				"",
				"Allows partial turns and can be used",
				"when there are no valid attack target.",
			}, "\n")),
			OnClick: func() {
				if c.world.busy {
					return
				}
				c.onUnitWait(c.selectedUnit)
			},
		})
		b.Button.GetWidget().Disabled = true
		c.waitButton = b.Button
		c.actionCols.AddChild(b.Root)
		c.actionButtons = append(c.actionButtons, b.Button)
	}

	ui := game.G.UI.BuildAt(c.scene, topRows, 0)
	tooltipPanel := game.G.UI.NewPanel(gui.PanelConfig{})
	c.tooltipContents = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(28, 28),
		),
	)
	tooltipPanel.AddChild(c.tooltipContents)
	c.tooltipArea = widget.NewWindow(
		widget.WindowOpts.BlockLower(false),
		widget.WindowOpts.CloseMode(widget.NONE),
		widget.WindowOpts.Contents(tooltipPanel),
	)
	tooltipPanel.GetWidget().Visibility = widget.Visibility_Hide
	ui.AddWindow(c.tooltipArea)
}

func (c *Controller) onUnitSelected(u *unitNode) {
	c.selectedUnit = u
	if u == nil {
		c.waitButton.GetWidget().Disabled = true
		return
	}

	c.waitButton.GetWidget().Disabled = false
}

func (c *Controller) onUnitHover(u *unitNode) {
	if u == nil {
		c.tooltipArea.Contents.GetWidget().Visibility = widget.Visibility_Hide
		return
	}

	c.tooltipArea.Contents.GetWidget().Visibility = widget.Visibility_Show
	c.tooltipContents.RemoveChildren()

	rows := game.G.UI.NewTextGridRows(0)
	c.tooltipContents.AddChild(rows)

	{
		name := u.data.Archetype.Name + " " + u.data.Archetype.Recipe.Signature()
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{Text: name}))
	}

	if u.data.Stats.RegenHP == 0 {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("HP: %d/%d", u.data.HP, u.data.Stats.MaxHP),
			AlignLeft: true,
		}))
	} else {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("HP: %d/%d (%+d/turn)", u.data.HP, u.data.Stats.MaxHP, u.data.Stats.RegenHP),
			AlignLeft: true,
		}))
	}

	rows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text:      fmt.Sprintf("Movement: %d/%d (need %d for attack)", u.data.MovesLeft, u.data.Stats.BaseSpeed, u.data.Stats.AttackCost),
		AlignLeft: true,
	}))
	rows.AddChild(game.G.UI.NewText(gui.TextConfig{
		Text:      fmt.Sprintf("Wait: %d rounds", u.data.Stats.WaitRecovery),
		AlignLeft: true,
	}))
	if u.data.Stats.AttackRange == 1 {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Attack: %s %d (melee)", strings.Repeat("○", u.data.Stats.AttackRecovery), u.data.Stats.Attack),
			AlignLeft: true,
		}))
	} else {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Attack: %s %d (range %d)", strings.Repeat("○", u.data.Stats.AttackRecovery), u.data.Stats.Attack, u.data.Stats.AttackRange),
			AlignLeft: true,
		}))
	}

	rows.AddChild(game.G.UI.NewText(gui.TextConfig{}))

	tile := c.world.data[u.data.Pos.Y][u.data.Pos.X].origTile
	switch tile {
	case tileForest:
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      "[Forest: 50% ranged block]",
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	case tileHill:
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      "[Mountain: 50% melee block]",
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}

	if u.data.Stats.Lifesteal > 0 {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("%d%% lifesteal", int(100*u.data.Stats.Lifesteal)),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	if u.data.Stats.HolyAttack > 0 {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("+%d Attack vs Death", u.data.Stats.HolyAttack),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	pickColor := func(v int) graphics.ColorScale {
		if v > 0 {
			return styles.ImportantTextColor
		}
		return styles.RedTextColor
	}
	if u.data.Stats.Armor != 0 {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("%d global damage reduction", u.data.Stats.Armor),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	if u.data.Stats.FireResist != 0 {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("%+d armor against Fire", u.data.Stats.FireResist),
			AlignLeft: true,
			Color:     pickColor(u.data.Stats.FireResist).Color(),
		}))
	}
	if u.data.Stats.AirResist != 0 {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("%+d armor against Air", u.data.Stats.AirResist),
			AlignLeft: true,
			Color:     pickColor(u.data.Stats.AirResist).Color(),
		}))
	}
	if u.data.Stats.WaterResist != 0 {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("%+d armor against Water", u.data.Stats.WaterResist),
			AlignLeft: true,
			Color:     pickColor(u.data.Stats.WaterResist).Color(),
		}))
	}
	if u.data.Stats.ApplySlow > 0 {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Applies slow (%d turns)", u.data.Stats.ApplySlow),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	if u.data.Stats.Forester {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Fast forest movement"),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	if u.data.Stats.Mountainer {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Fast mountain movement"),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}
	if u.data.Stats.Flying {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Flying - unrestricted movement"),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}

	switch u.data.Stats.AttackArea {
	case dat.AttackAreaAround:
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Attacks damage all surrounding tiles"),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	case dat.AttackAreaRow:
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Attacks also damage left and right tiles"),
			AlignLeft: true,
			Color:     styles.ImportantTextColor.Color(),
		}))
	}

	if u.data.Slow > 0 {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      fmt.Sprintf("Slowed down for %d unit turns", u.data.Slow),
			AlignLeft: true,
			Color:     styles.RedTextColor.Color(),
		}))
	}

	if u.data.Stats.Archer {
		rows.AddChild(game.G.UI.NewText(gui.TextConfig{
			Text:      "50% melee damage penalty",
			AlignLeft: true,
			Color:     styles.RedTextColor.Color(),
		}))
	}

	w, h := c.tooltipArea.Contents.PreferredSize()
	pos := gmath.Vec{X: game.G.WindowSize.X - float64(w) - 20, Y: 20}
	rect := gmath.Rect{Min: pos, Max: pos.Add(gmath.Vec{X: float64(w), Y: float64(h)})}
	c.tooltipArea.SetLocation(rect.ToStd())
}

func (c *Controller) onUnitWait(u *unitNode) {
	if u == nil {
		return
	}
	u.data.Wait = 3
	u.data.PrevTurn = c.world.turn
	c.world.nextTurn()
}

func (c *Controller) healUnit(u *unitNode, amount int) {
	missingHP := u.data.Stats.MaxHP - u.data.HP
	if missingHP > 0 {
		u.data.HP = gmath.ClampMax(u.data.HP+amount, u.data.Stats.MaxHP)
		healed := gmath.ClampMax(amount, missingHP)
		n := NewFloatingTextNode(FloatingTextNodeConfig{
			Pos:       u.pos.Sub(gmath.Vec{Y: 14}),
			ExtraTime: 0.6,
			Text:      "+" + strconv.Itoa(healed),
			Layer:     3,
			Color:     styles.GreenColor,
		})
		c.scene.AddObject(n)
	}
}

func (c *Controller) dealDamage(defender *unitNode, damage int) {
	clr := hoverColor
	if defender.data.Alliance == 0 {
		clr = styles.RedTextColor
	}

	n := NewFloatingTextNode(FloatingTextNodeConfig{
		Pos:       defender.pos.Sub(gmath.Vec{Y: 14}),
		ExtraTime: 0.6,
		Text:      strconv.Itoa(damage),
		Layer:     3,
		Color:     clr,
	})
	c.scene.AddObject(n)

	defender.data.HP -= damage
	if defender.data.HP <= 0 {
		c.onUnitDied(defender)
	}
}

func (c *Controller) attackUnit(attacker, defender *unitNode) {
	if attacker.data.Stats.ApplySlow > 0 {
		defender.data.Slow += attacker.data.Stats.ApplySlow
	}

	damage := float64(attacker.data.Stats.Attack)
	dist := attacker.data.Pos.Dist(defender.data.Pos)
	if attacker.data.Stats.Archer && dist < 2 {
		damage /= 2
	}
	if defender.data.Stats.WaterResist != 0 {
		if attacker.data.Archetype.Recipe.HasWater {
			damage -= float64(defender.data.Stats.WaterResist)
		}
	}
	if defender.data.Stats.AirResist != 0 {
		if attacker.data.Archetype.Recipe.HasAir {
			damage -= float64(defender.data.Stats.AirResist)
		}
	}
	if defender.data.Stats.FireResist != 0 {
		if attacker.data.Archetype.Recipe.HasFire {
			damage -= float64(defender.data.Stats.FireResist)
		}
	}
	if attacker.data.Stats.HolyAttack > 0 {
		if defender.data.Archetype.Recipe.HasDeath {
			damage += float64(attacker.data.Stats.HolyAttack)
		}
	}
	tile := c.world.getRealTile(defender.data.Pos)
	switch tile {
	case tileForest:
		if dist > 1 {
			damage /= 2
		}
	case tileHill:
		if dist == 1 {
			damage /= 2
		}
	}
	damage = gmath.ClampMin(damage-float64(defender.data.Stats.Armor), 1)

	if attacker.data.Stats.Lifesteal > 0 {
		maxHP := defender.data.HP
		steal := damage * attacker.data.Stats.Lifesteal
		steal = gmath.Clamp(steal, 1, float64(maxHP))
		c.healUnit(attacker, gmath.Iround(steal))
	}

	c.dealDamage(defender, gmath.Iround(damage))
}

func (c *Controller) onUnitRangedAttackRequest(attacker, defender *unitNode) {
	c.waitingProjectile = true
	c.world.busy = true

	m := attacker.pos.DistanceTo(defender.pos) / 1000.0

	img := attacker.data.Archetype.ProjectileImage
	if img == 0 {
		img = assets.ImageProjectileArrow
	}

	arrow := newArrowNode(arrowNodeConfig{
		flightTime: 2.8 * m,
		arcPower:   game.G.Rand.FloatRange(200, 300) * (8 * m),
		fireFrom:   attacker.pos.Add(game.G.Rand.Offset(-6, 6)),
		fireTo:     defender.pos.Add(game.G.Rand.Offset(-8, 8)),
		image:      game.G.Loader.LoadImage(img).Data,
	})
	arrow.EventDone.Connect(nil, func(arg gsignal.Void) {
		c.waitingProjectile = false
		c.world.busy = false

		c.executeAttackRequest(attacker, defender)
	})
	c.scene.AddObject(arrow)
}

func (c *Controller) executeAttackRequest(attacker, defender *unitNode) {

	c.attackUnit(attacker, defender)

	{
		var offsets []pathing.GridCoord
		switch attacker.data.Stats.AttackArea {
		case dat.AttackAreaRow:
			offsets = offsetsLeftRight
		case dat.AttackAreaAround:
			offsets = offsets4
		}
		for _, offset := range offsets {
			pos := defender.data.Pos.Add(offset)
			if pos.X < 0 || pos.Y < 0 {
				continue
			}
			if pos.X >= c.world.width || pos.Y >= c.world.height {
				continue
			}
			cell := &c.world.data[pos.Y][pos.X]
			if cell.unit == nil {
				continue
			}
			d2 := cell.unit
			if d2.data.Alliance != defender.data.Alliance {
				continue
			}
			c.attackUnit(attacker, d2)
		}
	}

	if attacker.data.Fresh {
		attacker.data.PrevTurn = c.world.turn
	}

	attacker.data.Wait = attacker.data.Stats.AttackRecovery
	attacker.data.PrevAttackTargetID = defender.data.ID
	c.world.nextTurn()
}

func (c *Controller) onUnitAttackRequest(attacker, defender *unitNode) {
	game.G.PlaySound(attacker.data.Archetype.AttackSound)

	if attacker.data.Stats.Archer {
		dist := attacker.data.Pos.Dist(defender.data.Pos)
		if dist > 1 {
			// It's a ranged attack.
			c.onUnitRangedAttackRequest(attacker, defender)
			return
		}
	}

	c.executeAttackRequest(attacker, defender)
}

func (c *Controller) onUnitDied(u *unitNode) {
	game.G.PlaySound(u.data.Archetype.DieSound)

	deathAnim := newShaderNode(shaderNodeConfig{
		Time:   1.0,
		Image:  u.sprite.GetImage(),
		Shader: assets.ShaderMelt,
		Pos:    u.pos,
		Flip:   u.data.Alliance == 0,
	})
	c.scene.AddObject(deathAnim)

	c.world.clearUnitCell(u)
	u.Dispose()
	gslices.Delete(&c.world.units, u)

	onlyAlliance0 := true
	onlyAlliance1 := true
	for _, u := range c.world.units {
		if u.data.Alliance == 0 {
			onlyAlliance1 = false
		}
		if u.data.Alliance == 1 {
			onlyAlliance0 = false
		}
	}

	leftToSpawn := 0
	for _, list := range c.spawnable {
		if len(list) > 0 {
			leftToSpawn += len(list)
		}
	}
	if onlyAlliance0 && leftToSpawn > 0 {
		onlyAlliance0 = false
	}

	if onlyAlliance0 {
		c.onCombatOver(true)
		return
	}
	if onlyAlliance1 {
		c.onCombatOver(false)
		return
	}
}

func (c *Controller) doTransition() {
	if c.victory {
		mission := game.G.Session.Mission()
		if mission.PostHook != nil {
			mission.PostHook(game.G.Session.Campaign)
		}
		game.G.Session.Campaign.Mission++
		if mission.Combat.RewardLevel > 0 {
			game.ChangeScene(newRewardController(c.back, mission.Combat.RewardLevel))
		} else {
			game.ChangeScene(c.back)
		}
		return
	}
	c.goBack()
}

func (c *Controller) onCombatOver(victory bool) {
	if c.transition {
		return
	}
	c.transition = true
	c.transitionDelay = 1
	c.victory = victory
}

func (c *Controller) onUnitMoveRequest(u *unitNode, path pathing.BuildPathResult) {
	if u.data.Fresh {
		u.data.Slow = gmath.ClampMin(u.data.Slow-1, 0)
	}

	u.data.Fresh = false
	u.data.PrevTurn = c.world.turn

	// if path.Cost > u.data.MovesLeft {
	// 	// A partial move.

	// } else {
	// 	u.data.MovesLeft -= path.Cost
	// 	c.world.moveUnit(u, path.Finish)
	// }

	c.world.busy = true
	c.movementStepProgress = 1
	c.movementProgressScaler = float64(path.Steps.Len()) / 0.6
	c.movingUnit = u
	c.movementSteps = path.Steps
}

func (c *Controller) onMovementStopped(cell pathing.GridCoord) {
	c.world.busy = false
	c.world.moveUnit(c.movingUnit, cell)
	c.movingUnit.syncPos()
	c.movingUnit = nil
}

func (c *Controller) advanceUnitMovement(delta float64) {
	c.movementStepProgress += c.movementProgressScaler * delta

	if c.movementStepProgress >= 1 {
		currentCell := c.world.posToCoord(c.movingUnit.pos)
		if !c.movementSteps.HasNext() {
			c.onMovementStopped(currentCell)
			return
		}
		game.G.PlaySound(assets.AudioFootstep)
		c.movementStepProgress = 0
		step := c.movementSteps.Next()
		c.movementNextPos = movePos(c.movingUnit.pos, step)

		nextCell := c.world.posToCoord(c.movementNextPos)
		cost := c.world.pathgrid.GetCellCost(nextCell, getUnitLayer(c.movingUnit))
		if c.movingUnit.data.MovesLeft < int(cost) {
			c.onMovementStopped(currentCell)
			return
		}
		c.movingUnit.data.MovesLeft -= int(cost)
	} else {
		c.movingUnit.pos = c.movingUnit.pos.LinearInterpolate(c.movementNextPos, c.movementStepProgress)
	}
}

func (c *Controller) initTiles() {
	numRows := len(c.template.Map)
	numCols := len(c.template.Map[0])
	width := numCols * 30
	height := numRows * 30

	tileOffset := gmath.VecFromStd(c.innerPanel.GetWidget().Rect.Min.Add(image.Pt(4, 3)))

	c.world.width = numCols
	c.world.height = numRows
	c.world.mapOffset = tileOffset

	c.world.pathgrid = pathing.NewGrid(pathing.GridConfig{
		WorldWidth:  uint(width),
		WorldHeight: uint(height),
		CellWidth:   30,
		CellHeight:  30,
	})
	c.world.pathstar = pathing.NewAStar(pathing.AStarConfig{
		NumCols: uint(numCols),
		NumRows: uint(numRows),
	})

	c.world.data = make([][]mapCell, height)
	for i := range c.world.data {
		c.world.data[i] = make([]mapCell, width)
	}

	treeShader := graphics.NewShader(game.G.Loader.LoadShader(assets.ShaderTree).Data)
	treeShader.SetVec2Value("TimeVec", c.world.timeVec.AsSlice())

	i := 1
	for row, runes := range c.template.Map {
		for col, ch := range runes {
			offset := gmath.Vec{
				X: float64(col) * 30,
				Y: float64(row) * 30,
			}
			spr := graphics.NewSprite()
			c.scene.AddGraphics(spr, 1)
			colorScale := graphics.ColorScale{R: 1, G: 1, B: 1, A: 1}
			if i%2 == 0 {
				colorScale = colorScale.ScaleRGB(0.9)
			}
			spr.SetColorScale(colorScale)
			var tileKind uint8
			switch ch {
			case '.':
				tileKind = tilePlain
			case 'M':
				tileKind = tileHill
				mountain := graphics.NewSprite()
				mountain.SetImage(game.G.Loader.LoadImage(assets.ImageTileMountain).Data)
				mountain.Pos.Offset = offset.Add(tileOffset).Add(gmath.Vec{X: 15, Y: 14})
				c.scene.AddGraphics(mountain, 1)
			case 'F':
				tileKind = tileForest
				positions := []gmath.Vec{
					{X: 7, Y: 10},
					{X: 23, Y: 9},
					{X: 18, Y: 12},
					{X: 20, Y: 20},
				}
				for _, pos := range positions {
					tree := graphics.NewSprite()
					tree.SetImage(game.G.Loader.LoadImage(assets.ImageTileTree).Data)
					tree.Pos.Offset = offset.Add(tileOffset).Add(pos)
					tree.Shader = treeShader
					c.scene.AddGraphics(tree, 1)
				}

			default:
				panic(fmt.Errorf("invalid tile: %c", ch))
			}

			c.world.pathgrid.SetCellTile(pathing.GridCoord{X: col, Y: row}, tileKind)
			c.world.data[row][col].origTile = uint8(tileKind)

			spr.SetImage(game.G.Loader.LoadImage(assets.ImageTileGrass).Data)
			spr.Pos.Offset = offset.Add(tileOffset)
			spr.SetCentered(false)
			i++
		}
	}
}

func (c *Controller) spawnEnemies(list []string) {
	spawnLocs := make([][]pathing.GridCoord, c.world.height)
	for row := range spawnLocs {
		spawnLocs[row] = make([]pathing.GridCoord, 2)
		for col := range spawnLocs[row] {
			spawnLocs[row][col] = pathing.GridCoord{X: col + (c.world.width - 2), Y: row}
		}
	}

	gmath.RandIterate(&game.G.Rand, list, func(enemyName string) bool {
		arche := gslices.FindFunc(dat.UnitArchetypeList, func(a *dat.UnitArchetype) bool {
			return a.Name == enemyName
		})
		if arche == nil {
			panic(fmt.Errorf("invalid enemy: %q", enemyName))
		}

		var goodCoord pathing.GridCoord
		for col := 1; col >= 0; col-- {
			gmath.RandIterate(&game.G.Rand, spawnLocs, func(pair []pathing.GridCoord) bool {
				coord := pair[col]
				if c.world.pathgrid.GetCellTile(coord) != tileOccupied {
					goodCoord = coord
					return true
				}
				return false
			})
			if !goodCoord.IsZero() {
				break
			}
		}
		if goodCoord.IsZero() {
			return true
		}

		u := c.world.unitFromSlot(&dat.UnitSlot{
			Archetype: arche,
		})
		u.Alliance = 1
		u.Pos = goodCoord
		n := c.world.newUnitNode(u)
		c.world.moveUnit(n, u.Pos)
		n.syncPos()
		c.scene.AddObject(n)
		return false
	})
}

func (c *Controller) deployTroops() {
	for i, slot := range game.G.Session.Campaign.Units {
		u := c.world.unitFromSlot(slot)
		u.Alliance = 0
		u.Pos = pathing.GridCoord{X: 0, Y: i}
		n := c.world.newUnitNode(u)
		c.world.moveUnit(n, u.Pos)
		n.syncPos()
		c.scene.AddObject(n)
	}

	c.spawnEnemies(c.template.Enemies)
	// i := 0
	// gmath.RandIterate(&game.G.Rand, c.template.Enemies, func(enemyName string) bool {
	// 	arche := gslices.FindFunc(dat.UnitArchetypeList, func(a *dat.UnitArchetype) bool {
	// 		return a.Name == enemyName
	// 	})
	// 	if arche == nil {
	// 		panic(fmt.Errorf("invalid enemy: %q", enemyName))
	// 	}
	// 	u := c.world.unitFromSlot(&dat.UnitSlot{
	// 		Archetype: arche,
	// 	})
	// 	u.Alliance = 1
	// 	u.Pos = pathing.GridCoord{X: c.world.width - 1, Y: c.world.height - i - 1}
	// 	n := c.world.newUnitNode(u)
	// 	c.world.moveUnit(n, u.Pos)
	// 	n.syncPos()
	// 	c.scene.AddObject(n)
	// 	i++
	// 	return false
	// })
}

func (c *Controller) initAfterDraw() {
	c.initTiles()
	c.deployTroops()

	if c.debug {
		c.debugRects = make([][]*graphics.Rect, c.world.height)
		for i := range c.debugRects {
			c.debugRects[i] = make([]*graphics.Rect, c.world.width)
			for j := range c.debugRects[i] {
				rect := graphics.NewRect(28, 28)
				rect.SetCentered(false)
				rect.SetFillColorScale(styles.RedTextColor.ScaleAlpha(0.5))
				rect.Pos.Offset = gmath.Vec{
					X: float64(j*30) + 1,
					Y: float64(i*30) + 1,
				}.Add(c.world.mapOffset)
				c.scene.AddGraphics(rect, 2)
				c.debugRects[i][j] = rect
			}
		}
	}

	c.scene.AddObject(c.world.player)

	c.world.EventNextTurn.Connect(nil, func(arg gsignal.Void) {
		for _, b := range c.actionButtons {
			b.GetWidget().Disabled = true
		}

		if c.world.turnAlliance == 1 {
			c.maybeSpawnEnemies()
			c.spawnTurnCounter++
		}

		for _, u := range c.world.units {
			if u.data.Stats.RegenHP == 0 {
				continue
			}
			if u.data.Stats.RegenHP > 0 && u.data.Wait == 0 {
				c.healUnit(u, u.data.Stats.RegenHP)
				continue
			}
			if u.data.Wait == 0 {
				c.dealDamage(u, -u.data.Stats.RegenHP)
			}
		}

		// Check if the current side can make any turns.
		canMove := false
		for _, u := range c.world.units {
			if u.data.Alliance != c.world.turnAlliance {
				continue
			}
			if u.data.Wait == 0 {
				canMove = true
				break
			}
		}
		if !canMove {
			c.world.nextTurn()
			return
		}

		if c.world.turnAlliance == 0 {
			u := gmath.RandIterate(&game.G.Rand, c.world.units, func(u *unitNode) bool {
				if u.data.Alliance != 0 {
					return false
				}
				return u.data.Wait == 0
			})
			if u != nil {
				c.world.player.SetUnit(u)
			}
		}
	})

	c.world.turnAlliance = 1
	c.world.nextTurn()
}

func (c *Controller) maybeSpawnEnemies() {
	if len(c.spawnable) == 0 {
		return
	}

	for turn, list := range c.spawnable {
		if turn > c.spawnTurnCounter {
			continue
		}
		if len(list) == 0 {
			continue
		}
		c.spawnEnemies(list)
		delete(c.spawnable, turn)
	}
}

func (c *Controller) Update(delta float64) {
	if c.debug {
		for row, cols := range c.debugRects {
			for col, rect := range cols {
				// tile := c.world.pathgrid.GetCellTile(pathing.GridCoord{
				// 	X: col,
				// 	Y: row,
				// })
				// rect.SetVisibility(tile != tileOccupied)
				rect.SetVisibility(c.world.data[row][col].unit != nil)
			}
		}
	}

	if c.waitingProjectile {
		return
	}

	if c.transition {
		c.transitionDelay -= delta
		if c.transitionDelay <= 0 {
			c.doTransition()
		}
	}

	if !c.initialized && game.G.UI.Ready {
		c.initAfterDraw()
		c.initialized = true
	}

	c.world.timeVec.X += float32(delta)

	if c.movingUnit != nil {
		c.advanceUnitMovement(delta)
	}

	if c.world.turnAlliance == 1 {
		if !c.transition {
			c.computer.Update(delta)
		}
	}

	if game.G.Input.ActionIsJustPressed(controls.ActionSkipLevel) {
		c.victory = true
		c.doTransition()
	}
	if game.G.Input.ActionIsJustPressed(controls.ActionRestart) {
		c.goBack()
	}
	if game.G.Input.ActionIsJustPressed(controls.ActionBack) {
		c.goBack()
	}
}

func (c *Controller) goBack() {
	mission := game.G.Session.Mission()
	if mission.Reset != nil {
		mission.Reset(game.G.Session.Campaign)
	}
	game.ChangeScene(game.G.MakeRosterController())
}
