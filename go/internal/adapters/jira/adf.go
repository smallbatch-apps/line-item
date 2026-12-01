package jira

// ADF is a node in Atlassian Document Format, the JSON rich text Jira Cloud
// uses for comments. Only the few node types the cost comment needs are built.
type ADF map[string]any

func Doc(blocks ...ADF) ADF {
	return ADF{"type": "doc", "version": 1, "content": blocks}
}

func Paragraph(parts ...ADF) ADF {
	return ADF{"type": "paragraph", "content": parts}
}

func Text(s string) ADF {
	return ADF{"type": "text", "text": s}
}

func Bold(s string) ADF {
	return ADF{"type": "text", "text": s, "marks": []ADF{{"type": "strong"}}}
}

func Link(s, href string) ADF {
	return ADF{"type": "text", "text": s, "marks": []ADF{{"type": "link", "attrs": ADF{"href": href}}}}
}

func Heading(level int, s string) ADF {
	return ADF{"type": "heading", "attrs": ADF{"level": level}, "content": []ADF{Text(s)}}
}

// Table builds a table with a header row; every cell is plain text.
func Table(header []string, rows [][]string) ADF {
	cell := func(kind, s string) ADF {
		return ADF{"type": kind, "content": []ADF{Paragraph(Text(s))}}
	}
	row := func(kind string, cells []string) ADF {
		out := make([]ADF, len(cells))
		for i, c := range cells {
			out[i] = cell(kind, c)
		}
		return ADF{"type": "tableRow", "content": out}
	}
	content := []ADF{row("tableHeader", header)}
	for _, r := range rows {
		content = append(content, row("tableCell", r))
	}
	return ADF{"type": "table", "attrs": ADF{"isNumberColumnEnabled": false, "layout": "default"}, "content": content}
}
