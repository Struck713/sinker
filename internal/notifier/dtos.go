package notifier

type Notifier struct {
	Id   int64  `json:"id"`
	Slug string `json:"slug"`
	Url  string `json:"url"`
	Name string `json:"name"`
}

type CreateRequest struct {
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Color int    `json:"color"`
	Url   string `json:"url"`
}

type DeleteResponse struct {
	Id int64 `json:"id"`
}

type UpdateRequest struct {
	Name  string `json:"name"`
	Color int    `json:"color"`
	Url   string `json:"url"`
}

type UpdateResponse struct {
	Id int64 `json:"id"`
	UpdateRequest
}
