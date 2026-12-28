package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestTokenAliasConsumers(t *testing.T) {
	p, q := cliProbe(t, "basic")
	base, alias := "base.elyx#colors.accent", "brand.elyx#brand.main"
	writeBoard(t, p, "base.elyx", "export colors = tokens {accent: #6042CD}")
	writeBoard(t, p, "brand.elyx", `import "base.elyx" as B
export brand = tokens {main: B.colors.accent}`)
	// The same literal colour and the same address in metadata must not add uses.
	writeBoard(t, p, "use.elyx", `import "brand.elyx" as R
btn = frame {width:40px, height:20px, fill:R.brand.main}
plain = frame {left:60px, width:40px, height:20px, fill:#00FF00, meta:{document:"brand.elyx#brand.main"}}`)
	color := func() object {
		n := q.data("tree", object{"path": "use.elyx", "ref": "btn"})["tree"].(object)
		return n["style"].(object)["fills"].([]any)[0].(object)["color"].(object)
	}
	before := color()
	writeBoard(t, p, "base.elyx", "export colors = tokens {accent: #00FF00}")
	after := color()
	if before["value"] == after["value"] || before["token"] != after["token"] || !strings.HasSuffix(after["token"].(string), alias) {
		t.Fatal(before, after)
	}
	r := q.data("references", object{"address": base})
	if len(r["results"].([]any)) != 0 || r["partial"] != false || r["coverage"].(object)["tokenAliasDependencies"] != "unsupported" {
		t.Fatal(r)
	}

	r = q.data("references", object{"address": base, "additionalBindings": []string{alias, alias, base}})
	c := r["coverage"].(object)
	rows := r["results"].([]any)
	if r["partial"] != false || len(rows) != 1 || c["primaryMatched"] != false || !reflect.DeepEqual(c["additionalBindings"], []any{alias}) {
		t.Fatal(r)
	}
	row := rows[0].(object)
	if row["source"] != "use.elyx#btn" || row["relation"] != "uses_token" || row["destination"] != alias || row["additionalBinding"] != true {
		t.Fatal(row)
	}
}

func TestReExportConsumers(t *testing.T) {
	p, q := cliProbe(t, "react")
	writeBoard(t, p, "index.ts", "export {Preview as Widget} from './Preview'")
	writeBoard(t, p, "second.elyx", `import "index.ts" as ui
later = frame : ui.Widget {width:640px, height:800px, props:{scenario:"later"}}`)
	in := object{"address": "Preview.tsx#Preview"}
	first := q.data("references", in)
	if first["partial"] != false || len(first["results"].([]any)) != 1 || first["coverage"].(object)["reactReExportDependencies"] != "unsupported" {
		t.Fatal(first)
	}
	in["additionalBindings"] = []string{"index.ts#Widget"}
	r := q.data("references", in)
	rows := r["results"].([]any)
	if r["partial"] != false || len(rows) != 2 || r["coverage"].(object)["primaryMatched"] != true {
		t.Fatal(r)
	}
	firstRow, secondRow := rows[0].(object), rows[1].(object)
	if firstRow["source"] != "board.elyx#morning" || firstRow["destination"] != in["address"] || firstRow["additionalBinding"] != nil ||
		secondRow["source"] != "second.elyx#later" || secondRow["destination"] != "index.ts#Widget" || secondRow["relation"] != "rendered_by" || secondRow["additionalBinding"] != true {
		t.Fatal(rows)
	}
	in["limit"] = 1
	r = q.data("references", in)
	if r["partial"] != true || r["truncated"] != true || len(r["results"].([]any)) != 1 {
		t.Fatal(r)
	}
}

func TestBindingInput(t *testing.T) {
	if !symbolAddress("ui components/Preview.tsx#Preview") {
		t.Fatal("spaces inside project paths must be preserved")
	}
	q := probe{t, session(t, fixture(t, "basic"))}
	for _, overrides := range []object{
		{"direction": "outgoing"}, {"overridePath": ""}, {"address": "doc.md"},
		{"additionalBindings": []string{"./widget.ts#Widget"}},
		{"address": ".#Widget"},
		{"additionalBindings": []string{"index.ts#Widget", ".#Widget"}},
		{"additionalBindings": []string{"index.ts#Widget "}},
		{"additionalBindings": []string{"index.ts# Widget"}},
		{"additionalBindings": []string{" index.ts#Widget"}},
		{"additionalBindings": []string{"index.ts #Widget"}},
		{"additionalBindings": []string{"index.ts#\x00"}},
		{"additionalBindings": []string{"index\n.ts#Widget"}},
		{"additionalBindings": strings.Fields("a#A b#B c#C d#D e#E f#F g#G h#H i#I j#J k#K l#L m#M n#N o#O p#P q#Q")},
	} {
		args := object{"address": "widget.ts#Widget", "additionalBindings": []string{"index.ts#Widget"}}
		for key, v := range overrides {
			args[key] = v
		}
		r, err := q.cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "design_references", Arguments: args})
		if err != nil || !r.IsError || r.StructuredContent != nil || !strings.Contains(r.Content[0].(*mcp.TextContent).Text, "additionalBindings") {
			t.Fatal(args, r, err)
		}
	}
}

func TestAddressEvidence(t *testing.T) {
	_, q := cliProbe(t, "react")
	for _, tc := range []struct {
		address, form string
		match, hint   bool
	}{
		{"./Preview.tsx#Preview", "literal", false, true},
		{".#Preview", "literal", false, true},
		{"Preview.tsx#Preview ", "literal", false, true},
		{"Preview.tsx#Unused", "file#symbol", false, false},
		{"wrong/Preview.tsx#Preview", "file#symbol", false, true},
		{"preview.tsx#Preview", "file#symbol", false, false},
		{"design.md", "literal", true, false},
		{"Preview.tsx#Preview", "file#symbol", true, false},
	} {
		r := q.data("references", object{"address": tc.address})
		c := r["coverage"].(object)
		if tc.address == "preview.tsx#Preview" && c["caseVariant"] != "Preview.tsx#Preview" {
			t.Fatal(tc, r)
		}
		if tc.address == "Preview.tsx#Unused" && c["addressFile"] != "regular" ||
			tc.address == "wrong/Preview.tsx#Preview" && c["addressFile"] != "missing" ||
			tc.form == "literal" && c["addressFile"] != nil {
			t.Fatal(tc, r)
		}
		if (r["addressHint"] != nil) != tc.hint || c["addressForm"] != tc.form || c["primaryMatched"] != tc.match || c["destinationsVerified"] != false {
			t.Fatal(tc, r)
		}
	}
}
