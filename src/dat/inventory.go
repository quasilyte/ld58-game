package dat

type Inventory struct {
	Ingredients []*Ingredient
}

func (inv *Inventory) PushIngredient(item *Ingredient) {
	inv.Ingredients = append(inv.Ingredients, item)
}
