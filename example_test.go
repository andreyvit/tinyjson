package tinyjson_test

import (
	"fmt"

	"github.com/andreyvit/tinyjson"
)

type Foo struct {
	Name string
	Bars []*Bar
}

type Bar struct {
	Title string
	Count int
}

func (foo *Foo) DecodeJSON(raw *tinyjson.Raw) {
	for key := raw.StartObject(); key != nil; key = raw.ContinueObject() {
		switch key.Str() {
		case "name":
			foo.Name = raw.Str()
		case "bars":
			for raw.StartArray(); raw.ContinueArray(); {
				bar := new(Bar)
				bar.DecodeJSON(raw)
				foo.Bars = append(foo.Bars, bar)
			}
		default:
			panic("invalid key " + key.Str())
		}
	}
}

func (bar *Bar) DecodeJSON(raw *tinyjson.Raw) {
	for key := raw.StartObject(); key != nil; key = raw.ContinueObject() {
		switch key.Str() {
		case "title":
			bar.Title = raw.Str()
		case "count":
			bar.Count = raw.Int()
		default:
			panic("invalid key " + key.Str())
		}
	}
}

func Example() {
	raw := tinyjson.Raw(`{"name":"test","bars":[{"title":"one","count":1},{"title":"two","count":2}]}`)
	var foo Foo
	foo.DecodeJSON(&raw)
	raw.EnsureEOF()

	fmt.Println(foo.Name)
	for _, bar := range foo.Bars {
		fmt.Println(bar.Title, bar.Count)
	}

	// Output: test
	// one 1
	// two 2
}

func ExampleRaw_Skip() {
	raw := tinyjson.Raw(`{"id":42,"meta":{"tags":["a","b"],"extra":true},"name":"tiny"}`)
	var id int
	var name string
	for key := raw.StartObject(); key != nil; key = raw.ContinueObject() {
		switch key.Str() {
		case "id":
			id = raw.Int()
		case "name":
			name = raw.Str()
		default:
			raw.Skip()
		}
	}
	raw.EnsureEOF()

	fmt.Println(id, name)
	// Output: 42 tiny
}

func ExampleRaw_Null() {
	raw := tinyjson.Raw(`{"name":"tiny","nickname":null}`)
	var name string
	var nickname *string
	for key := raw.StartObject(); key != nil; key = raw.ContinueObject() {
		switch key.Str() {
		case "name":
			name = raw.Str()
		case "nickname":
			if !raw.Null() {
				s := raw.Str()
				nickname = &s
			}
		default:
			raw.Skip()
		}
	}
	raw.EnsureEOF()

	fmt.Println(name, nickname == nil)
	// Output: tiny true
}

func ExampleRaw_Value() {
	raw := tinyjson.Raw(`{"ok":true,"items":[1,"two",null]}`)
	val := raw.Value().(map[string]any)
	raw.EnsureEOF()

	fmt.Println(val["ok"], val["items"])
	// Output: true [1 two <nil>]
}
