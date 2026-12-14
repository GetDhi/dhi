package seed

import (
	"dhi/internal/blogsamples"
	"dhi/internal/document"
)

func kitchenNotebookDocument(imageID string) (map[string]any, error) {
	copy := blogsamples.DefaultFormattingContent()
	copy.Introduction = "A kitchen notebook is more than a collection of recipes. It holds the little details that make dinner easier: a useful ratio, a shopping list, a photograph, or a thought to return to tomorrow. Here is a tour of the ways we keep those notes at John's Kitchen."
	copy.Quote = "A recipe is a starting point. Taste, adjust, and make it your own."
	copy.Citation = "John's kitchen notebook"
	copy.Bullets = []string{"Keep lemons, garlic, and good olive oil within reach.", "Choose one seasonal vegetable to build dinner around.", "Write down the changes you would make next time."}
	copy.Steps = []string{"Read the recipe before you begin.", "Measure the ingredients and warm the pan.", "Taste before serving, then add the finishing touches."}
	copy.Checklist = []string{"Wash and chop the vegetables.", "Set the table and fill the water jug.", "Bring the warm bread to the table."}
	copy.Code = "const servings = 4;\nconst pastaPerPerson = 75; // grams\n\nconsole.log(servings * pastaPerPerson); // 300 grams"
	copy.Table = [][]string{{"Ingredient", "For two", "For four"}, {"Dried pasta", "150 g", "300 g"}, {"Garlic", "2 cloves", "4 cloves"}, {"Olive oil", "2 tbsp", "4 tbsp"}, {"Lemon", "Half", "One"}}
	copy.ImageID = imageID
	copy.ImageAlt = "An illustration of weeknight lemon pasta from John's Kitchen."
	copy.ImageCaption = "A simple pantry dinner: lemon, garlic, olive oil, and a little patience."
	copy.LeftTitle = "Cook tonight"
	copy.LeftBody = "Finish the pasta in its sauce, adding a splash of cooking water until everything comes together. A warm bowl and a handful of herbs are all it needs."
	copy.RightTitle = "Save for tomorrow"
	copy.RightBody = "Keep leftover sauce in a covered container in the fridge. Warm it gently with a splash of water before adding freshly cooked pasta."
	normalized, _, err := document.NormalizeValue(blogsamples.FormattingGuide(copy), seedEditorialAllowedNodes)
	return normalized, err
}
