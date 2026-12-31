package local

import (
	"reflect"
	"testing"
)

func TestMoveToFront(t *testing.T) {
	files := []string{"./model/resnet.onnx", "./model/resnet_ls.onnx", "./other.onnx"}
	cases := []struct {
		name, preferred string
		want            []string
	}{
		{"remembered file comes first", "model/resnet_ls.onnx", []string{"./model/resnet_ls.onnx", "./model/resnet.onnx", "./other.onnx"}},
		{"already first", "./model/resnet.onnx", files},
		{"nothing remembered", "", files},
		{"remembered file not in the list", "model/gone.onnx", files},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := moveToFront(files, c.preferred); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("moveToFront(%q) = %v, want %v", c.preferred, got, c.want)
			}
		})
	}
}
