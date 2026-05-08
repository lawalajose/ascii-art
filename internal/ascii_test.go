package internal

import (
	"os"
	"testing"
)

func TestAscii(t *testing.T) {
	_ = os.Chdir("../")
	tests := []struct {
		input    string
		expected string
	}{
		{
			input:    "Hello",
			expected: ` _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
`,
		},
		{
			input:    "Hello\nThere",
			expected: ` _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
 _______   _                           
|__   __| | |                          
   | |    | |__     ___   _ __    ___  
   | |    |  _ \   / _ \ | '__|  / _ \ 
   | |    | | | | |  __/ | |    |  __/ 
   |_|    |_| |_|  \___| |_|     \___| 
                                       
                                       
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Ascii(tt.input)
			if got != tt.expected {
				t.Errorf("Test:\n%q\nExpected:\n%s\nGot:\n%s", tt.input, tt.expected, got)
			}
		})
	}
}
