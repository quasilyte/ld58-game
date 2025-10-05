//kage:unit pixels
//go:build ignore

package main

var TimeVec vec2
var Seed float

func Fragment(dstPos vec4, srcPos vec2, _ vec4) vec4 {
	sizes := imageSrc0Size()
	pos := srcPos

	clr := imageSrc0At(srcPos)
	if clr.a == 1 {
		time := TimeVec[0]
		pos.x += (sin((dstPos.y+srcPos.y)+(0.8*time)) * 0.025) * sizes.y
	}

	return imageSrc0At(pos)
}
