package context

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContext(t *testing.T) {
	// Arrange

	contextTests := []struct {
		name          string
		flow          string
		expectedFlow  string
		layer         string
		expectedLayer string
	}{
		{
			name:          "Test #1",
			flow:          "testFlow",
			expectedFlow:  "testFlow",
			layer:         "testLayer",
			expectedLayer: "testLayer",
		},
		{
			name:          "Test #2",
			flow:          "testFlow",
			expectedFlow:  "testFlow",
			layer:         "testLayer",
			expectedLayer: "testLayer",
		},
		{
			name:          "Test #2",
			flow:          "testFlow",
			expectedFlow:  "testFlow",
			layer:         "testLayer",
			expectedLayer: "testLayer",
		},
		{
			name:          "Test #2",
			flow:          "testFlow",
			expectedFlow:  "testFlow",
			layer:         "testLayer",
			expectedLayer: "testLayer",
		},
	}

	for _, test := range contextTests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			// Act
			ctx := NewContext().
				WithFlow(test.flow).
				WithLayer(test.layer)

			layer, err := ctx.GetLayer()
			flow, err := ctx.GetFlow()

			// Assert
			assert.Equal(t, layer, test.expectedLayer)
			assert.Equal(t, flow, test.expectedFlow)
			assert.Nil(t, err)
		})
	}
}

func TestContextWithoutParams(t *testing.T) {
	// Arrange
	contextTests := []struct {
		name  string
		layer string
		flow  string
	}{
		{
			name:  "Test #1",
			layer: "test",
			flow:  "",
		},
		{
			name: "Test #2",
			flow: "test",
		},
		{
			name: "Test #3",
		},
	}

	for _, test := range contextTests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			// Act
			ctx := NewContext()

			_, err := ctx.GetLayer()
			_, err = ctx.GetFlow()

			// Assert
			assert.NotNil(t, err)
		})
	}
}
