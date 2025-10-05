package assets

import (
	resource "github.com/quasilyte/ebitengine-resource"

	_ "image/png"
)

func registerImageResources(loader *resource.Loader) {
	resources := map[resource.ImageID]resource.ImageInfo{
		ImageUIPanel: {Path: "image/ui/panel.png"},

		ImageUIButtonIdle:     {Path: "image/ui/button_idle.png"},
		ImageUIButtonDisabled: {Path: "image/ui/button_disabled.png"},
		ImageUIButtonHover:    {Path: "image/ui/button_hover.png"},
		ImageUIButtonPressed:  {Path: "image/ui/button_pressed.png"},

		ImageShaderMask: {Path: "image/noise.png"},

		ImageProjectileArrow:     {Path: "image/arrow.png"},
		ImageProjectileFireball:  {Path: "image/fireball.png"},
		ImageProjectileMagicball: {Path: "image/magicball.png"},
		ImageProjectileDarkball:  {Path: "image/darkball.png"},

		ImageActionWait:  {Path: "image/action_wait.png"},
		ImageWaitCounter: {Path: "image/wait_counter.png"},

		ImageIconMeleeAttack:          {Path: "image/icon_melee_attack.png"},
		ImageIconMeleeAttackDisabled:  {Path: "image/icon_melee_attack_disabled.png"},
		ImageIconRangedAttack:         {Path: "image/icon_ranged_attack.png"},
		ImageIconRangedAttackDisabled: {Path: "image/icon_ranged_attack_disabled.png"},

		ImageTileGrass:    {Path: "image/tiles/grass.png"},
		ImageTileTree:     {Path: "image/tiles/tree.png"},
		ImageTileMountain: {Path: "image/tiles/mountain.png"},

		ImageEmpty:             {Path: "image/ingredient/empty.png"},
		ImageIngSkull:          {Path: "image/ingredient/skull.png"},
		ImageIngCursedBone:     {Path: "image/ingredient/cursed_bone.png"},
		ImageIngVampireFang:    {Path: "image/ingredient/vampire_fang.png"},
		ImageIngLichPhylactery: {Path: "image/ingredient/lich_phylactery.png"},
		ImageIngCandle:         {Path: "image/ingredient/candle.png"},
		ImageIngNeclaceOfFaith: {Path: "image/ingredient/necklace_of_faith.png"},
		ImageIngHolyDagger:     {Path: "image/ingredient/holy_dagger.png"},
		ImageIngBomberry:       {Path: "image/ingredient/bomberry.png"},
		ImageIngFireShards:     {Path: "image/ingredient/fire_shards.png"},
		ImageIngLavium:         {Path: "image/ingredient/lavium.png"},
		ImageIngGreenberry:     {Path: "image/ingredient/greenberry.png"},
		ImageIngGlyphOfWind:    {Path: "image/ingredient/glyph_of_wind.png"},
		ImageIngSylphFavor:     {Path: "image/ingredient/sylph_tears.png"},
		ImageIngIcicle:         {Path: "image/ingredient/icicle.png"},
		ImageIngAzurite:        {Path: "image/ingredient/azurite.png"},
		ImageIngWinterEssence:  {Path: "image/ingredient/winter_essence.png"},
		ImageIngSeaCharm:       {Path: "image/ingredient/sea_charm.png"},
		ImageIngArcaneDust:     {Path: "image/ingredient/arcane_dust.png"},
		ImageIngSoulRune:       {Path: "image/ingredient/soulrune.png"},

		ImageUnitIceStalker:      {Path: "image/unit/ice_stalker.png"},
		ImageUnitLightSlime:      {Path: "image/unit/light_slime.png"},
		ImageUnitElfScout:        {Path: "image/unit/elf_scout.png"},
		ImageUnitElfArcher:       {Path: "image/unit/elf_archer.png"},
		ImageUnitDarkSlime:       {Path: "image/unit/dark_slime.png"},
		ImageUnitDarkElfFighter:  {Path: "image/unit/dark_elf.png"},
		ImageUnitDarkElfAssassin: {Path: "image/unit/dark_elf_archer.png"},
		ImageUnitSkeleton:        {Path: "image/unit/skeleton.png"},
		ImageUnitGoburin:         {Path: "image/unit/goburin.png"},
		ImageUnitFireSpirit:      {Path: "image/unit/fire_spirit.png"},
		ImageUnitWisp:            {Path: "image/unit/wisp.png"},
		ImageUnitEldenwisp:       {Path: "image/unit/elder_wisp.png"},
		ImageUnitPaladin:         {Path: "image/unit/paladin.png"},
		ImageUnitTroll:           {Path: "image/unit/troll.png"},
		ImageUnitWaterElemental:  {Path: "image/unit/water_elemental.png"},
		ImageUnitFlamethrower:    {Path: "image/unit/flamethrower.png"},
		ImageUnitSorceress:       {Path: "image/unit/sorceress.png"},
		ImageUnitBishop:          {Path: "image/unit/bishop.png"},
		ImageUnitReaper:          {Path: "image/unit/reaper.png"},
		ImageUnitLich:            {Path: "image/unit/lich.png"},
	}

	for id, info := range resources {
		loader.ImageRegistry.Set(id, info)
		loader.LoadImage(id)
	}
}

const (
	ImageNone resource.ImageID = iota

	ImageUIPanel

	ImageUIButtonDisabled
	ImageUIButtonIdle
	ImageUIButtonHover
	ImageUIButtonPressed

	ImageShaderMask

	ImageActionWait
	ImageWaitCounter

	ImageIconMeleeAttack
	ImageIconMeleeAttackDisabled
	ImageIconRangedAttack
	ImageIconRangedAttackDisabled

	ImageTileGrass
	ImageTileTree
	ImageTileMountain

	ImageProjectileArrow
	ImageProjectileFireball
	ImageProjectileMagicball
	ImageProjectileDarkball

	ImageEmpty
	ImageIngSkull
	ImageIngCursedBone
	ImageIngVampireFang
	ImageIngLichPhylactery
	ImageIngCandle
	ImageIngNeclaceOfFaith
	ImageIngHolyDagger
	ImageIngBomberry
	ImageIngFireShards
	ImageIngLavium
	ImageIngGreenberry
	ImageIngGlyphOfWind
	ImageIngSylphFavor
	ImageIngIcicle
	ImageIngAzurite
	ImageIngWinterEssence
	ImageIngSeaCharm
	ImageIngArcaneDust
	ImageIngSoulRune

	ImageUnitIceStalker
	ImageUnitLightSlime
	ImageUnitElfScout
	ImageUnitElfArcher
	ImageUnitDarkSlime
	ImageUnitDarkElfFighter
	ImageUnitSkeleton
	ImageUnitDarkElfAssassin
	ImageUnitGoburin
	ImageUnitFireSpirit
	ImageUnitWisp
	ImageUnitEldenwisp
	ImageUnitPaladin
	ImageUnitTroll
	ImageUnitWaterElemental
	ImageUnitFlamethrower
	ImageUnitSorceress
	ImageUnitBishop
	ImageUnitReaper
	ImageUnitLich
)
