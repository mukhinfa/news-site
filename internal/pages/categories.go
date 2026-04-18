package pages

type Category struct {
	Slug  string
	Title string
}

var categories = []Category{
	{Slug: "food", Title: "Еда"},
	{Slug: "animals", Title: "Животные"},
	{Slug: "cars", Title: "Машины"},
	{Slug: "sport", Title: "Спорт"},
	{Slug: "music", Title: "Музыка"},
	{Slug: "tech", Title: "Технологии"},
	{Slug: "other", Title: "Прочее"},
}
