module github.com/example/myapp

go 1.24.6

// Use the local piccolo module as a tool
tool github.com/akhilmhdh/piccolo

replace github.com/akhilmhdh/piccolo => ../

require (
	github.com/akhilmhdh/piccolo v0.0.0-00010101000000-000000000000 // indirect
	golang.org/x/sync v0.19.0 // indirect
)
