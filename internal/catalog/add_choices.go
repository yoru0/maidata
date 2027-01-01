package catalog

import "github.com/yoru0/maidata/internal/ops"

type AddChoice struct {
	Label  string
	Detail string
	set    func(options *ops.AddOptions)
}

func AddChoices() []AddChoice {
	return []AddChoice{
		{"Leave out songs below your level", "", func(o *ops.AddOptions) { o.RemoveSongs = true }},
		{"Remove difficulty slots below your level", "", func(o *ops.AddOptions) { o.RemoveSlots = true }},
		{"Leave out .mp4 videos", "", func(o *ops.AddOptions) { o.DeleteMP4 = true }},
		{"Remove preview markers", "demo_seek and demo_len", func(o *ops.AddOptions) { o.RemoveDemoSeek = true }},
		{"Add the exact level to the artist", "for example [14.2]", func(o *ops.AddOptions) { o.AddConstants = true }},
		{"Create the .adx pack", "replaces the version's old pack", func(o *ops.AddOptions) { o.Pack = true }},
	}
}

func AddOptions(picked []int) ops.AddOptions {
	var options ops.AddOptions
	choices := AddChoices()
	for _, i := range picked {
		choices[i].set(&options)
	}
	return options
}
