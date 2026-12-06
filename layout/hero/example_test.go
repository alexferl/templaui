package hero_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexferl/templaui/layout/hero"
)

func ExampleVideo() {
	video := hero.Video(hero.VideoProps{IsTransparent: true})
	var b strings.Builder
	if err := video.Render(context.Background(), &b); err != nil {
		panic(err)
	}

	fmt.Println(b.String())

	// Output:
	// <div class="hero-video is-transparent"></div>
}

func ExampleButtons() {
	actions := hero.Buttons()
	var b strings.Builder
	if err := actions.Render(context.Background(), &b); err != nil {
		panic(err)
	}

	fmt.Println(b.String())

	// Output:
	// <div class="hero-buttons"></div>
}
