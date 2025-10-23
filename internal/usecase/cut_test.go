package usecase_test

import (
	"testing"
	"unix_cut_lite/internal/domain"
	"unix_cut_lite/internal/usecase"

	"github.com/stretchr/testify/require"
)

func TestCut(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		opts     domain.CutOptions
		expected string
		wantErr  error
	}{
		{
			name:  "single field",
			input: "a,b,c,d\n1,2,3,4",
			opts: domain.CutOptions{
				FieldList: "2",
				Delimiter: ',',
			},
			expected: "b\n2",
		},
		{
			name:  "multiple fields",
			input: "a,b,c,d\n1,2,3,4",
			opts: domain.CutOptions{
				FieldList: "1,3",
				Delimiter: ',',
			},
			expected: "a,c\n1,3",
		},
		{
			name:  "range",
			input: "a,b,c,d\n1,2,3,4",
			opts: domain.CutOptions{
				FieldList: "2-4",
				Delimiter: ',',
			},
			expected: "b,c,d\n2,3,4",
		},
		{
			name:  "open range",
			input: "a,b,c,d\n1,2,3,4",
			opts: domain.CutOptions{
				FieldList: "2-",
				Delimiter: ',',
			},
			expected: "b,c,d\n2,3,4",
		},
		{
			name:  "from start",
			input: "a,b,c,d\n1,2,3,4",
			opts: domain.CutOptions{
				FieldList: "-3",
				Delimiter: ',',
			},
			expected: "a,b,c\n1,2,3",
		},
		{
			name:  "only delimited",
			input: "a,b,c\nno-delimiter\nx,y,z",
			opts: domain.CutOptions{
				FieldList:     "1",
				Delimiter:     ',',
				OnlyDelimited: true,
			},
			expected: "a\nx",
		},
		{
			name:  "tab delimiter",
			input: "a\tb\tc\n1\t2\t3",
			opts: domain.CutOptions{
				FieldList: "2",
				Delimiter: '\t',
			},
			expected: "b\n2",
		},
		{
			name:  "invalid field range",
			input: "a,b,c",
			opts: domain.CutOptions{
				FieldList: "abc",
				Delimiter: ',',
			},
			wantErr: domain.ErrInvalidFieldRange,
		},
		{
			name:  "zero field",
			input: "a,b,c",
			opts: domain.CutOptions{
				FieldList: "0",
				Delimiter: ',',
			},
			wantErr: domain.ErrFieldNumIsZero,
		},
		{
			name:  "overlapping ranges",
			input: "a,b,c,d,e",
			opts: domain.CutOptions{
				FieldList: "1-3,2-4",
				Delimiter: ',',
			},
			expected: "a,b,c,d",
		},
		{
			name:  "duplicate fields",
			input: "a,b,c,d",
			opts: domain.CutOptions{
				FieldList: "2,2,2",
				Delimiter: ',',
			},
			expected: "b",
		},
		{
			name:  "out of range field",
			input: "a,b,c",
			opts: domain.CutOptions{
				FieldList: "5",
				Delimiter: ',',
			},
			expected: "",
		},
		{
			name:  "empty input",
			input: "",
			opts: domain.CutOptions{
				FieldList: "1",
				Delimiter: ',',
			},
			expected: "",
		},
		{
			name:  "single line no delimiter",
			input: "no-delimiter-here",
			opts: domain.CutOptions{
				FieldList: "1",
				Delimiter: ',',
			},
			expected: "no-delimiter-here",
		},
		{
			name:  "single line no delimiter with -s flag",
			input: "no-delimiter-here",
			opts: domain.CutOptions{
				FieldList:     "1",
				Delimiter:     ',',
				OnlyDelimited: true,
			},
			expected: "",
		},
		{
			name:  "mixed fields and ranges",
			input: "a,b,c,d,e,f",
			opts: domain.CutOptions{
				FieldList: "1,3-5,6",
				Delimiter: ',',
			},
			expected: "a,c,d,e,f",
		},
		{
			name:  "reverse order fields",
			input: "a,b,c,d",
			opts: domain.CutOptions{
				FieldList: "4,2,1",
				Delimiter: ',',
			},
			expected: "a,b,d",
		},
		{
			name:  "space delimiter",
			input: "hello world test",
			opts: domain.CutOptions{
				FieldList: "2",
				Delimiter: ' ',
			},
			expected: "world",
		},
		{
			name:  "pipe delimiter",
			input: "field1|field2|field3\nval1|val2|val3",
			opts: domain.CutOptions{
				FieldList: "1,3",
				Delimiter: '|',
			},
			expected: "field1|field3\nval1|val3",
		},
		{
			name:  "empty fields in input",
			input: "a,,c,d\n1,,3,4",
			opts: domain.CutOptions{
				FieldList: "2,4",
				Delimiter: ',',
			},
			expected: ",d\n,4",
		},
		{
			name:  "invalid range format",
			input: "a,b,c",
			opts: domain.CutOptions{
				FieldList: "1-2-3",
				Delimiter: ',',
			},
			wantErr: domain.ErrInvalidFieldRange,
		},
		{
			name:  "empty range",
			input: "a,b,c",
			opts: domain.CutOptions{
				FieldList: "-",
				Delimiter: ',',
			},
			wantErr: domain.ErrInvalidFieldRange,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result, err := usecase.Cut(tt.input, tt.opts)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expected, result)
		})
	}
}
