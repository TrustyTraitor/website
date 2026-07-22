build_dir := "./build/"
src := "./"

watch:
    go tool templ generate -watch -cmd "just build run"

build:
    go build -o {{ build_dir }} {{ src }}
    mkdir ./build/static || true
    cp -rl ./web/static/* ./build/static/

templ:
    go tool templ generate

clean:
    rm -r {{ build_dir }} || true

run:
    ./build/website
