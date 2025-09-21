package structs

type Manga struct {
	Name       string
	Tag        []string
	Manga_link string
	Cover_link string
}

type Extension_detail struct {
	Name     string
	Base_url string
	Lang     []string
	Filters  string
}
