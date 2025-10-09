package creational

import "fmt"

func Prototype() {
	file := &File{name: "file.txt"}
	cloneFile := file.Clone()
	fmt.Println(cloneFile)

	folder := &Folder{name: "folder", files: []IPrototype{file, cloneFile}}
	cloneFolder := folder.Clone()
	fmt.Println(cloneFolder)
}

type IPrototype interface {
	Clone() IPrototype
	String() string
}

type File struct {
	name string
}

func (p *File) Clone() IPrototype {
	return &File{name: p.name + "_clone"}
}
func (p *File) String() string {
	return p.name
}

type Folder struct {
	name  string
	files []IPrototype
}

func (p *Folder) Clone() IPrototype {
	files := make([]IPrototype, len(p.files))
	for i, file := range p.files {
		files[i] = file.Clone()
	}
	return &Folder{name: p.name + "_clone", files: files}
}
func (p *Folder) String() string {
	return fmt.Sprintf("Folder: %s, Files: %v", p.name, p.files)
}
