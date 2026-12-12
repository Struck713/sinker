package dashboard

type CreateRequest struct {
	Slug  string `form:"slug"`
	Type  string `form:"type"`
	Name  string `form:"name"`
	Color int    `form:"color"`
	Url   string `form:"url"`
}
