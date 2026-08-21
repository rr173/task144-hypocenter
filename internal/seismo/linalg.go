package seismo

// linalg provides the tiny linear-algebra helper (4×4 normal-equation solve)
// used by the Geiger hypocenter locator. Pure Go, no dependencies.

// solveNormal4 solves the 4×4 system A x = b via Gauss-Jordan elimination with
// partial pivoting. A is row-major 4×4, b length 4. Returns x and ok=false
// when the system is singular (caller treats that as a no-update iteration).
func solveNormal4(A [4][4]float64, b [4]float64) ([4]float64, bool) {
	// Augmented matrix 4×5.
	var aug [4][5]float64
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			aug[i][j] = A[i][j]
		}
		aug[i][4] = b[i]
	}
	for col := 0; col < 4; col++ {
		// Partial pivot: largest absolute value in this column.
		pivot := col
		maxv := absf(aug[col][col])
		for r := col + 1; r < 4; r++ {
			if v := absf(aug[r][col]); v > maxv {
				maxv = v
				pivot = r
			}
		}
		if maxv < 1e-12 {
			return [4]float64{}, false
		}
		if pivot != col {
			aug[col], aug[pivot] = aug[pivot], aug[col]
		}
		pv := aug[col][col]
		for r := 0; r < 4; r++ {
			if r == col {
				continue
			}
			factor := aug[r][col] / pv
			if factor == 0 {
				continue
			}
			for c := col; c < 5; c++ {
				aug[r][c] -= factor * aug[col][c]
			}
		}
	}
	var x [4]float64
	for i := 0; i < 4; i++ {
		x[i] = aug[i][4] / aug[i][i]
	}
	return x, true
}

func absf(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
