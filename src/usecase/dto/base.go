package dto

type IdName struct {
	Id   int
	Name string
}

type CreateFile struct {
	Name        string
	Directory   string
	Description string
	MimeType    string
}

type UpdateFile struct {
	Description string
}

type File struct {
	IdName
	Directory   string
	Description string
	MimeType    string
}

type CreateItem struct {
	Name        string
	Description string
	Enabled     bool
}

type UpdateItem struct {
	Name        string
	Description string
	Enabled     bool
}

type Item struct {
	IdName
	Description string
	Enabled     bool
}
