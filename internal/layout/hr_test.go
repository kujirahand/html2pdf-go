package layout

import (
	"math"
	"testing"
)

// A plain <hr> is a block box with a 1px border on every side, so it
// produces four line items: the top and bottom edges are the visible
// horizontal rule, the side edges are 1.5pt tall.
func TestHRDefaultBorder(t *testing.T) {
	pages := run(t, `<hr>`)
	lines := lineItems(pages[0])
	if len(lines) != 4 {
		t.Fatalf("got %d line items, want 4", len(lines))
	}
	horizontal := 0
	for _, l := range lines {
		if math.Abs(l.LineWidth-0.75) > 1e-6 {
			t.Errorf("line width = %v, want 0.75 (1px)", l.LineWidth)
		}
		if l.Style != "" && l.Style != "solid" {
			t.Errorf("line style = %q, want solid (inset is normalized)", l.Style)
		}
		if math.Abs(l.Color.R-128.0/255) > 1e-6 || l.Color.R != l.Color.G || l.Color.R != l.Color.B {
			t.Errorf("line color = %v, want #808080", l.Color)
		}
		if l.X1 != l.X2 {
			horizontal++
			if l.X2-l.X1 < 500 {
				t.Errorf("horizontal line spans %vpt, want most of the page width", l.X2-l.X1)
			}
		}
	}
	if horizontal != 2 {
		t.Errorf("got %d horizontal lines, want 2", horizontal)
	}
}

// An author stylesheet beats the UA defaults even at the same
// specificity: only the border style is restated here, the width and
// color of the top border come from the sheet.
func TestHRStyleElementOverride(t *testing.T) {
	pages := run(t, `<style>hr { border: none; border-top: 2px solid #00f }</style><hr>`)
	lines := lineItems(pages[0])
	if len(lines) != 1 {
		t.Fatalf("got %d line items, want 1", len(lines))
	}
	l := lines[0]
	if math.Abs(l.LineWidth-1.5) > 1e-6 {
		t.Errorf("line width = %v, want 1.5 (2px)", l.LineWidth)
	}
	if l.Color.B != 1 || l.Color.R != 0 || l.Color.G != 0 {
		t.Errorf("line color = %v, want blue", l.Color)
	}
}

// Author CSS wins over the UA defaults: with the other sides switched
// off, only the styled top border remains.
func TestHRCSSBorderOverride(t *testing.T) {
	pages := run(t, `<hr style="border: none; border-top: 3px dashed #f00">`)
	lines := lineItems(pages[0])
	if len(lines) != 1 {
		t.Fatalf("got %d line items, want 1", len(lines))
	}
	l := lines[0]
	if math.Abs(l.LineWidth-2.25) > 1e-6 {
		t.Errorf("line width = %v, want 2.25 (3px)", l.LineWidth)
	}
	if l.Style != "dashed" {
		t.Errorf("line style = %q, want dashed", l.Style)
	}
	if l.Color.R != 1 || l.Color.G != 0 || l.Color.B != 0 {
		t.Errorf("line color = %v, want red", l.Color)
	}
}

// The hr box and its margins push the following block down, compared
// to the same blocks without an hr between them. Divs are used because
// they have no margins of their own, so the growth is exactly the hr
// margins (0.5em = 6pt each side) plus its 1.5pt border box.
func TestHRMarginsSeparateFollowingText(t *testing.T) {
	withHR := textItems(run(t, `<div>前</div><hr><div>後</div>`))
	withoutHR := textItems(run(t, `<div>前</div><div>後</div>`))
	if len(withHR) != 2 || len(withoutHR) != 2 {
		t.Fatalf("got %d and %d text items, want 2 and 2", len(withHR), len(withoutHR))
	}
	dWith := withHR[1].Y - withHR[0].Y
	dWithout := withoutHR[1].Y - withoutHR[0].Y
	if growth := dWith - dWithout; growth <= 12 || growth >= 15 {
		t.Errorf("block gap grows by %vpt with an hr, want 13.5 (6pt margin + 1.5pt box + 6pt margin)", growth)
	}
}
