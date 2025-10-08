package structural

import "fmt"

func Composite() {
	file1 := &File{Name: "file1"}
	file2 := &File{Name: "file2"}

	folder1 := &Folder{Name: "folder1"}
	folder2 := &Folder{Name: "folder2"}
	folder1.Add(file1)
	folder2.Add(file2)
	folder1.Add(folder2)

	fmt.Println(folder1.Search("file1"))
	fmt.Println(folder1.Search("file2"))
	fmt.Println(folder1.Search("file3"))
}

type ISearch interface{
	Search(string) string
}

type File struct {
	Name string
}

func (f *File) Search(s string) string {
	if f.Name == s {
		return f.Name
	}
	return ""
}

type Folder struct {
	Name string
	Items []ISearch
}

func (f *Folder) Add(s ISearch) {
	f.Items=append(f.Items, s)
}

func (f *Folder) Search(s string) string {
	if f.Name == s {
		return f.Name
	}
	for _, item := range f.Items {
		if found := item.Search(s); found != "" {
			return found
		}
	}
	return ""
}