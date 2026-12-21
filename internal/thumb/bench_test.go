package thumb

import "testing"

func BenchmarkRender(b *testing.B) {
	art := fakeCover(1280, 720, 0)
	c := Card{Title: "Kesariya (From Brahmastra)", Artist: "Sony Music India", Views: "612345678", Duration: 268, Requester: "Hinata", Platform: "youtube"}
	for i := 0; i < b.N; i++ {
		Render(c, art)
	}
}
