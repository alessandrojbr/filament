// Package pages holds the admin panel's pages, one per file.
package pages

import filamentlaravel "github.com/filamentphp/filament-laravel-go"

func Dashboard() *filamentlaravel.Page {
	return filamentlaravel.NewPage("dashboard").Title("Dashboard").Schema(
		filamentlaravel.NewSection("Welcome").
			Description("This page is a schema the Laravel Go backend sends.").
			Schema(filamentlaravel.NewText("Add pages to a panel with Pages(), and content to a page with Schema().")),
		filamentlaravel.NewSection("Publication status").
			Description("Text styling follows form values without a server request.").
			Schema(
				filamentlaravel.NewText("Published").Color(filamentlaravel.ColorSuccess).Weight(filamentlaravel.TextWeightMedium).Badge(true),
				filamentlaravel.NewForm("publication").Schema(
					filamentlaravel.NewSelect("status").Options([]filamentlaravel.SelectOption{
						filamentlaravel.NewSelectOption("draft", "Draft"),
						filamentlaravel.NewSelectOption("published", "Published"),
						filamentlaravel.NewSelectOption("hidden", "Hidden"),
					}).Default("draft"),
					filamentlaravel.NewText("").
						Content(filamentlaravel.When(filamentlaravel.State("status").Eq("published"), "Ready for readers", "Not published yet")).
						Color(filamentlaravel.When(filamentlaravel.State("status").Eq("published"), filamentlaravel.ColorSuccess, filamentlaravel.ColorWarning)).
						Size(filamentlaravel.When(filamentlaravel.State("status").Eq("published"), filamentlaravel.TextSizeLg, filamentlaravel.TextSizeSm)).
						Weight(filamentlaravel.When(filamentlaravel.State("status").Eq("published"), filamentlaravel.TextWeightSemibold, filamentlaravel.TextWeightNormal)).
						Badge(filamentlaravel.State("status").Eq("published")).
						Hidden(filamentlaravel.State("status").Eq("hidden")),
				),
			),
		filamentlaravel.NewSection("Text presentation").
			Description("Semantic colors work for ordinary text and passive badges.").
			Schema(
				filamentlaravel.NewText("Neutral").Badge(true),
				filamentlaravel.NewText("Primary").Color(filamentlaravel.ColorPrimary).Badge(true),
				filamentlaravel.NewText("Published").Color(filamentlaravel.ColorSuccess).Badge(true),
				filamentlaravel.NewText("Information").Color(filamentlaravel.ColorInfo).Badge(true),
				filamentlaravel.NewText("Needs review").Color(filamentlaravel.ColorWarning).Badge(true),
				filamentlaravel.NewText("Changes required").Color(filamentlaravel.ColorDanger).Badge(true),
				filamentlaravel.NewText("Extra small").Size(filamentlaravel.TextSizeXs),
				filamentlaravel.NewText("Small (default)").Size(filamentlaravel.TextSizeSm),
				filamentlaravel.NewText("Medium").Size(filamentlaravel.TextSizeMd).Weight(filamentlaravel.TextWeightMedium),
				filamentlaravel.NewText("Large").Size(filamentlaravel.TextSizeLg).Weight(filamentlaravel.TextWeightSemibold),
				filamentlaravel.NewText("Extra large").Size(filamentlaravel.TextSizeXl).Weight(filamentlaravel.TextWeightBold),
				filamentlaravel.NewText("Awaiting editorial approval before this article is published to all readers.").Color(filamentlaravel.ColorWarning).Badge(true),
			),
	)
}
