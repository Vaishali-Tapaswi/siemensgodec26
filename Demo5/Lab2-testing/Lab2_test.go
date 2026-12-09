package main
 
import(
    "testing"
	"errors"
)
type test struct {
	n1 string 
	n2 string
	ans int 
	err error
} 
func TestDivide(t *testing.T) {

	testdata := make([]test, 0)

	testdata = append(testdata, test{"10", "5", 2, nil})
	testdata = append(testdata, test{"10", "0", 0, errors.New("require second args nonzero")})
	testdata = append(testdata, test{"a10", "5", 0, errors.New("invalid syntax")})
	testdata = append(testdata, test{"10", "a5", 0, errors.New("invalid syntax")})

	for _, td := range testdata {
		got, err := divide(td.n1, td.n2)
		if td.err == nil {
			if err != nil {
				t.Errorf("divide(%s,%s) unexpected error: %v", td.n1, td.n2, err)
			}
			if got != td.ans {
				t.Errorf("divide(%s,%s) = %d; want %d", td.n1, td.n2, got, td.ans)
			}
		} else {
			if err == nil {
				t.Errorf("divide(%s,%s) expected error but got nil", td.n1, td.n2)
			}
		}
	}
}