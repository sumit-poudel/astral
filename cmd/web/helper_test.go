package main

import "testing"

func Test_application_parseFileName(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
		want     string
	}{
		{
			name:     "correct",
			fileName: "sumit_poudel",
			want:     "sumit_poudel",
		},
		{
			name:     "space in between",
			fileName: "sumit poudel",
			want:     "sumit_poudel",
		},
		{
			name:     "space in beginning",
			fileName: " sumit poudel",
			want:     "sumit_poudel",
		},
		{
			name:     "space in end",
			fileName: "sumit poudel ",
			want:     "sumit_poudel",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var app application
			got := app.parseFileName(tt.fileName)
			if tt.want != got {
				t.Errorf("parseFileName() = %v, want %v", got, tt.want)
			}
		})
	}
}
