package domain

type CutOptions struct {
	FieldList     string // -f field-list
	Delimiter     byte   // -d input_delim_byte (default: '\t')
	OnlyDelimited bool   // -s
}
