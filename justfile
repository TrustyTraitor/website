build_dir := "./build/"
src := "./"

clean:
    rm -r {{ build_dir }}

templ:
    go tool templ generate

build: templ
    go build -o {{ build_dir }} {{ src }}

run:
    ./build/website
