package ui

// PicturePlay is how a Document plays its animated pictures
// (AnimatedPictures).
type PicturePlay uint8

const (
	// PlayNormally plays a picture as many times as its file says: one
	// that says three times rests after the third, one that says for ever
	// never rests.
	PlayNormally PicturePlay = iota
	// PlayOnce plays a picture's frames one time; it rests on the last.
	PlayOnce
	// PlayNever shows a picture's first frame and never moves it.
	PlayNever
)

// AnimatedPictures has the Document play its animated pictures as play
// says, wherever they show: elements, backgrounds, border images and
// masks. PlayNormally, the default, plays them as Chrome does. A picture
// that rests asks the window for no frame. As InstantScrolls, it is the
// reader's setting, so the Document in the window rules those it shows in
// its iframes.
func AnimatedPictures(play PicturePlay) DocumentOption {
	return func(d *Document) { d.picturePlay = play }
}

// AnimatedPictures is how the Document plays its animated pictures: its
// own setting.
func (d *Document) AnimatedPictures() PicturePlay { return d.picturePlay }

// SetAnimatedPictures changes it from the next frame, for the pictures
// already shown too: PlayNever puts them back to their first frame,
// PlayOnce rests those that have played once, and a picture that rested
// plays again where play lets it.
func (d *Document) SetAnimatedPictures(play PicturePlay) {
	if play == d.picturePlay {
		return
	}

	d.picturePlay = play
	d.replay.repaint = true
	d.why("set repaint by %s", caller())
	d.asker.ask()
}

// playAs has the pictures d holds play as play says from now on, where
// they played as d.playedAs.
func (d *Document) playAs(play PicturePlay) {
	if play == d.playedAs {
		return
	}

	fromStart := play == PlayNever || d.playedAs == PlayNever
	for _, p := range d.playing {
		if fromStart {
			p.rewind()
		} else {
			p.resume(d.clock)
		}
	}

	d.playedAs = play
	d.replay.repaint = true
	d.why("set repaint by %s", caller())
}

// rewind puts p back to its first frame, to begin when next drawn.
func (p *playing) rewind() {
	p.start = -1
	p.played = 0
	p.done = false
	p.show(0)
}

// resume has p, when it rests, begin its next play at now, if it has one
// left.
func (p *playing) resume(now float32) {
	if !p.done {
		return
	}

	p.start = now
	p.done = false
}

// playedOut reports whether p has played as many times as its file and
// play let it.
func (p *playing) playedOut(play PicturePlay) bool {
	if play == PlayOnce && p.played >= 1 {
		return true
	}

	plays := p.pic.Plays
	return plays > 0 && p.played >= plays
}

// show has p show its frame i, and reports whether that is another one.
func (p *playing) show(i int) bool {
	if i == p.frame {
		return false
	}

	p.frame = i
	p.tex.Image = p.pic.Frame(i)
	p.tex.Touch()

	return true
}
