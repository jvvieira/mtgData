package importer

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

const delverHeader = `"Edicao (PTBR)","Edicao (EN)","Edicao (Sigla)","Card (PT)","Card (EN)",Quantidade,"Qualidade (M NM SP MP HP D)","Idioma (BR EN DE ES FR IT JP KO RU TW)","Raridade (M R U C)","Cor (W U B R G M A L)",Extras,"Card #",Comentario`

func parse(t *testing.T, csv string) Result {
	t.Helper()
	res, err := ParseDelverLens(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("ParseDelverLens: %v", err)
	}
	return res
}

func TestParsesSampleFixture(t *testing.T) {
	// Synthetic case covering the fields the plan asserts on.
	input := delverHeader + "\n" +
		"\"Alara Reunida\",\"Alara Reborn\",arb,\"Arquitetos do Arbitrio\",\"Architects of Will\",4,,,C,M,,17,\n" +
		"\"Alara Reunida\",\"Alara Reborn\",arb,\"Bruxa Sangrenta\",\"Bloodbraid Elf\",4,,,U,M,,50,"

	res := parse(t, input)
	if len(res.Items) != 2 {
		t.Fatalf("len(Items) = %d, want 2", len(res.Items))
	}
	it := res.Items[0]
	if it.NameEn != "Architects of Will" {
		t.Errorf("NameEn = %q, want %q", it.NameEn, "Architects of Will")
	}
	if it.NamePt != "Arquitetos do Arbitrio" {
		t.Errorf("NamePt = %q, want %q", it.NamePt, "Arquitetos do Arbitrio")
	}
	if it.SetCode != "arb" {
		t.Errorf("SetCode = %q, want %q", it.SetCode, "arb")
	}
	if it.CollectorNumber != "17" {
		t.Errorf("CollectorNumber = %q, want %q", it.CollectorNumber, "17")
	}
	if it.Quantity != 4 {
		t.Errorf("Quantity = %d, want 4", it.Quantity)
	}
	if it.Color != "M" {
		t.Errorf("Color = %q, want %q", it.Color, "M")
	}
	if it.Rarity != "C" {
		t.Errorf("Rarity = %q, want %q", it.Rarity, "C")
	}
	if it.NameKey != "architects of will" {
		t.Errorf("NameKey = %q, want %q", it.NameKey, "architects of will")
	}
	if it.CMC != nil {
		t.Errorf("CMC = %v, want nil", *it.CMC)
	}
	if it.Enriched {
		t.Error("Enriched = true, want false")
	}
	if it.Manual {
		t.Error("Manual = true, want false")
	}
}

func TestParsesVersionedSampleFixture(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("testdata", "sample.csv"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	res, err := ParseDelverLens(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("ParseDelverLens: %v", err)
	}
	if len(res.Items) != 37 {
		t.Fatalf("len(Items) = %d, want 37", len(res.Items))
	}
	first := res.Items[0]
	if first.NameEn != "Architects of Will" || first.SetCode != "arb" || first.CollectorNumber != "17" || first.Quantity != 4 {
		t.Errorf("first item = %+v, want Architects of Will arb 17 qty 4", first)
	}
}

func TestDecodesISO8859Accents(t *testing.T) {
	row := "\"Conflu\u00EAncia\",\"Conflux\",conx,\"Card PT\",\"Card EN\",1,,,C,G,,1,"
	encodedRow, err := charmap.ISO8859_1.NewEncoder().Bytes([]byte(row))
	if err != nil {
		t.Fatalf("encode row as ISO-8859-1: %v", err)
	}
	var buf bytes.Buffer
	buf.WriteString(delverHeader)
	buf.WriteString("\n")
	buf.Write(encodedRow)

	res, err := ParseDelverLens(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("ParseDelverLens: %v", err)
	}
	if len(res.Items) != 1 {
		t.Fatalf("len(Items) = %d, want 1", len(res.Items))
	}
	if res.Items[0].SetNamePt != "Confluência" {
		t.Errorf("SetNamePt = %q, want %q", res.Items[0].SetNamePt, "Confluência")
	}
}

func TestSumsDuplicatePrinting(t *testing.T) {
	csv := delverHeader + "\n" +
		"\"Alara Reunida\",\"Alara Reborn\",arb,\"Arquitetos do Arbitrio\",\"Architects of Will\",4,,,C,M,,17,\n" +
		"\"Alara Reunida\",\"Alara Reborn\",arb,\"Arquitetos do Arbitrio\",\"Architects of Will\",4,,,C,M,,17,"
	res := parse(t, csv)
	if len(res.Items) != 1 {
		t.Fatalf("len(Items) = %d, want 1", len(res.Items))
	}
	if res.Items[0].Quantity != 8 {
		t.Errorf("Quantity = %d, want 8", res.Items[0].Quantity)
	}
}

func TestRejectsInvalidQuantityWithWarning(t *testing.T) {
	csv := delverHeader + "\n" +
		"\"Alara Reunida\",\"Alara Reborn\",arb,\"Arquitetos do Arbitrio\",\"Architects of Will\",0,,,C,M,,17,"
	res, err := ParseDelverLens(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("ParseDelverLens: %v", err)
	}
	if len(res.Items) != 0 {
		t.Errorf("len(Items) = %d, want 0", len(res.Items))
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("len(Warnings) = %d, want 1 (%v)", len(res.Warnings), res.Warnings)
	}
	if !strings.Contains(res.Warnings[0], "line 2") {
		t.Errorf("warning = %q, want it to mention line 2", res.Warnings[0])
	}
}

func TestEmptyQuantityDefaultsToOne(t *testing.T) {
	csv := delverHeader + "\n" +
		" ,\"FINAL FANTASY\",fin,,\"A Realm Reborn\",,,,R,G,,196,"
	res := parse(t, csv)
	if len(res.Items) != 1 {
		t.Fatalf("len(Items) = %d, want 1", len(res.Items))
	}
	if res.Items[0].Quantity != 1 {
		t.Errorf("Quantity = %d, want 1", res.Items[0].Quantity)
	}
	if res.Items[0].NameEn != "A Realm Reborn" {
		t.Errorf("NameEn = %q, want %q", res.Items[0].NameEn, "A Realm Reborn")
	}
}

func TestParsesUTF8CSV(t *testing.T) {
	row := " ,\"FINAL FANTASY\",fin,\"Aerith Gainsborough\",\"Aerith Gainsborough\",,,,R,W,,4,"
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM
	buf.WriteString(delverHeader)
	buf.WriteString("\n")
	buf.WriteString(row)

	res, err := ParseDelverLens(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("ParseDelverLens: %v", err)
	}
	if len(res.Items) != 1 {
		t.Fatalf("len(Items) = %d, want 1", len(res.Items))
	}
	if res.Items[0].Quantity != 1 {
		t.Errorf("Quantity = %d, want 1", res.Items[0].Quantity)
	}
	if res.Items[0].NameEn != "Aerith Gainsborough" {
		t.Errorf("NameEn = %q, want %q", res.Items[0].NameEn, "Aerith Gainsborough")
	}
}

func TestWrongHeaderIsError(t *testing.T) {
	_, err := ParseDelverLens(strings.NewReader("Name,Qty\nBolt,1\n"))
	if err == nil {
		t.Fatal("expected error for wrong header")
	}
}

func TestMergesDuplicatePrintingCaseInsensitiveCollector(t *testing.T) {
	csv := delverHeader + "\n" +
		`"FINAL FANTASY","FINAL FANTASY",fin,"Ragnarok, Divine Deliverance","Ragnarok, Divine Deliverance",1,,,R,M,,99B,` + "\n" +
		`"FINAL FANTASY","FINAL FANTASY",fin,"Ragnarok, Divine Deliverance","Ragnarok, Divine Deliverance",1,,,R,M,,99b,`
	res := parse(t, csv)
	if len(res.Items) != 1 {
		t.Fatalf("len(Items) = %d, want 1", len(res.Items))
	}
	if res.Items[0].Quantity != 2 {
		t.Fatalf("Quantity = %d, want 2", res.Items[0].Quantity)
	}
}

func TestMergesDFCFrontAndBackRowsSamePrinting(t *testing.T) {
	// Delver Lens can export transform cards as two rows (one per face) with
	// different face names but same collector number. They are the same physical printing.
	csv := delverHeader + "\n" +
		`"FINAL FANTASY","FINAL FANTASY",fin,"Cecil, Cavaleiro das Trevas","Cecil, Dark Knight",1,NM,EN,R,B,,91,` + "\n" +
		`"FINAL FANTASY","FINAL FANTASY",fin,"Cecil, Paladino Redimido","Cecil, Redeemed Paladin",1,NM,EN,R,W,,91,`
	res := parse(t, csv)
	if len(res.Items) != 1 {
		t.Fatalf("len(Items) = %d, want 1 (same DFC printing)", len(res.Items))
	}
	if res.Items[0].Quantity != 2 {
		t.Fatalf("Quantity = %d, want 2", res.Items[0].Quantity)
	}
}

func TestMergesDFCFrontAndBackRowsWithCollectorSuffix(t *testing.T) {
	// Some sources export faces as 91a/91b.
	csv := delverHeader + "\n" +
		`"FINAL FANTASY","FINAL FANTASY",fin,"Cecil, Cavaleiro das Trevas","Cecil, Dark Knight",1,NM,EN,R,B,,91a,` + "\n" +
		`"FINAL FANTASY","FINAL FANTASY",fin,"Cecil, Paladino Redimido","Cecil, Redeemed Paladin",1,NM,EN,R,W,,91b,`
	res := parse(t, csv)
	if len(res.Items) != 1 {
		t.Fatalf("len(Items) = %d, want 1 (same DFC printing)", len(res.Items))
	}
	if res.Items[0].Quantity != 2 {
		t.Fatalf("Quantity = %d, want 2", res.Items[0].Quantity)
	}
}

func TestDoesNotMergeDifferentPrintingsWithNumericSuffix(t *testing.T) {
	// "99" and "99b" can be different real printings/cards; do not merge.
	csv := delverHeader + "\n" +
		`"FINAL FANTASY","FINAL FANTASY",fin,"Fang, Fearless l'Cie","Fang, Fearless l'Cie",1,,,R,B,,99,` + "\n" +
		`"FINAL FANTASY","FINAL FANTASY",fin,"Ragnarok, Divine Deliverance","Ragnarok, Divine Deliverance",1,,,R,M,,99b,`
	res := parse(t, csv)
	if len(res.Items) != 2 {
		t.Fatalf("len(Items) = %d, want 2 (different printings)", len(res.Items))
	}
}
