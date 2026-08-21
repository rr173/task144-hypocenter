package seismo

import "math"

// PolarityObs is one P-wave first-motion observation at a station, with the
// takeoff geometry needed to evaluate the radiation pattern.
type PolarityObs struct {
	StationCode string
	TakeoffDeg  float64 // takeoff angle from vertical/up (0=up, 180=down)
	AzimuthDeg  float64 // station→event azimuth
	Motion      int     // +1 up, -1 down, 0 none
}

// MechanismSolution is the best-fit double-couple fault-plane solution.
type MechanismSolution struct {
	Strike      float64
	Dip         float64
	Rake        float64
	NPolarity   int
	NConsistent int
	TAzimuth    float64
	TPlunge     float64
	BAzimuth    float64
	BPlunge     float64
	PAzimuth    float64
	PPlunge     float64
}

// deg2rad constant.
const deg2radMech = math.Pi / 180.0

// radiationSign returns the sign (+1/-1/0) of the P-wave radiation pattern for
// a station given (strike, dip, rake) and the takeoff direction (azimuth to
// station, takeoff angle from up). The double-couple radiation amplitude in the
// far-field P wave is proportional to sin(2*strike_offset)... we use the
// standard formulation via the fault normal and slip direction.
//
// n  = fault-normal unit vector
// d  = slip direction unit vector
// For a direction r (unit, from source to station), the P radiation coefficient
// is proportional to (r·n)(r·d). Its sign is the predicted first motion.
func radiationSign(strike, dip, rake, stationAz, takeoffFromUp float64) int {
	// Build the fault normal n and slip vector d in a source-centered
	// coordinate system: x=north, y=east, z=down (standard seismology).
	// strike measured from north clockwise; dip from horizontal; rake measured
	// in the fault plane from horizontal.
	s := strike * deg2radMech
	d := dip * deg2radMech
	r := rake * deg2radMech

	// Fault-normal (points "out" of the footwall, roughly up-dip rotated):
	// nx = -sin(dip)*sin(strike); ny = sin(dip)*cos(strike); nz = -cos(dip)
	nx := -math.Sin(d) * math.Sin(s)
	ny := math.Sin(d) * math.Cos(s)
	nz := -math.Cos(d)

	// Slip direction: along the fault plane, rake from strike direction.
	// ux = cos(rake)*cos(strike) + sin(rake)*cos(dip)*sin(strike)
	// uy = cos(rake)*sin(strike) - sin(rake)*cos(dip)*cos(strike)
	// uz = -sin(rake)*sin(dip)
	ux := math.Cos(r)*math.Cos(s) + math.Sin(r)*math.Cos(d)*math.Sin(s)
	uy := math.Cos(r)*math.Sin(s) - math.Sin(r)*math.Cos(d)*math.Cos(s)
	uz := -math.Sin(r) * math.Sin(d)

	// Ray direction r from source to station. Azimuth stationAz (deg, from
	// north clockwise), takeoffFromUp (0 = straight up = -z, 90 = horizontal).
	// In (x=north, y=east, z=down): up is -z.
	az := stationAz * deg2radMech
	tk := takeoffFromUp * deg2radMech
	// horizontal projection direction: north component cos(az), east sin(az).
	rx := math.Sin(tk) * math.Cos(az) // north
	ry := math.Sin(tk) * math.Sin(az) // east
	rz := -math.Cos(tk)               // up component (negative down)
	if tk > 90*math.Pi/180 {
		// downward takeoff: rz positive (down)
		rz = math.Abs(rz) * -1
	}

	coeff := (rx*nx + ry*ny + rz*nz) * (rx*ux + ry*uy + rz*uz)
	if coeff > 1e-9 {
		return 1
	}
	if coeff < -1e-9 {
		return -1
	}
	return 0
}

// stressAxes computes the T (tension), B (null) and P (pressure) axes from
// (strike, dip, rake). The principal axes of the double couple are the
// eigenvectors of the moment tensor; analytically, T = n + d (normalised), and
// P = n - d (normalised), B = n × d. Azimuth (from north) and plunge (from
// horizontal, 0=horizontal 90=vertical) are returned in degrees.
func stressAxes(strike, dip, rake float64) (tAz, tPl, bAz, bPl, pAz, pPl float64) {
	s := strike * deg2radMech
	d := dip * deg2radMech
	r := rake * deg2radMech

	nx := -math.Sin(d) * math.Sin(s)
	ny := math.Sin(d) * math.Cos(s)
	nz := -math.Cos(d)
	ux := math.Cos(r)*math.Cos(s) + math.Sin(r)*math.Cos(d)*math.Sin(s)
	uy := math.Cos(r)*math.Sin(s) - math.Sin(r)*math.Cos(d)*math.Cos(s)
	uz := -math.Sin(r) * math.Sin(d)

	// T = n + d ; P = n - d ; B = n × d  (x=north,y=east,z=down)
	tx, ty, tz := nx+ux, ny+uy, nz+uz
	px, py, pz := nx-ux, ny-uy, nz-uz
	// B = n × d
	bx, by, bz := ny*uz-nz*uy, nz*ux-nx*uz, nx*uy-ny*ux

	tAz, tPl = axisAzPlunge(tx, ty, tz)
	bAz, bPl = axisAzPlunge(bx, by, bz)
	pAz, pPl = axisAzPlunge(px, py, pz)
	return
}

// axisAzPlunge converts a (north, east, down) vector to azimuth (from north,
// 0..360) and plunge (0..90 from horizontal).
func axisAzPlunge(north, east, down float64) (float64, float64) {
	horiz := math.Sqrt(north*north + east*east)
	mag := math.Sqrt(horiz*horiz + down*down)
	if mag < 1e-12 {
		return 0, 0
	}
	plunge := math.Atan2(math.Abs(down), horiz) * 180 / math.Pi
	if down < 0 {
		// vector points up: flip to its opposite (axes are bidirectional).
		north, east, down = -north, -east, -down
	}
	az := math.Atan2(east, north) * 180 / math.Pi
	if az < 0 {
		az += 360
	}
	return roundTo(az, 1), roundTo(plunge, 1)
}

// SolveFocalMechanism grid-searches (strike, dip, rake) to maximise the number
// of consistent P first-motion polarities. Returns the best solution plus ok.
// Requires at least minPolarities observations; otherwise returns ok=false.
func SolveFocalMechanism(obs []PolarityObs, minPolarities int) (MechanismSolution, bool) {
	usable := 0
	for _, o := range obs {
		if o.Motion != 0 {
			usable++
		}
	}
	if usable < minPolarities || usable == 0 {
		return MechanismSolution{}, false
	}
	var best MechanismSolution
	best.NConsistent = -1
	best.NPolarity = usable
	for strike := 0.0; strike < 360; strike += 10 {
		for dip := 10.0; dip <= 90; dip += 10 {
			for rake := -180.0; rake < 180; rake += 20 {
				cons := 0
				for _, o := range obs {
					if o.Motion == 0 {
						continue
					}
					sign := radiationSign(strike, dip, rake, o.AzimuthDeg, o.TakeoffDeg)
					if sign == o.Motion {
						cons++
					}
				}
				if cons > best.NConsistent {
					best.NConsistent = cons
					best.Strike = strike
					best.Dip = dip
					best.Rake = rake
				}
			}
		}
	}
	if best.NConsistent < 0 {
		return MechanismSolution{}, false
	}
	// Local refinement around the best (±10° in rake, ±5° dip, ±10° strike).
	s0, d0, r0 := best.Strike, best.Dip, best.Rake
	for dStrike := -10.0; dStrike <= 10; dStrike += 5 {
		for dDip := -5.0; dDip <= 5; dDip += 5 {
			for dRake := -10.0; dRake <= 10; dRake += 5 {
				strike := s0 + dStrike
				dip := d0 + dDip
				rake := r0 + dRake
				if dip < 0 {
					dip = 0
				}
				if dip > 90 {
					dip = 90
				}
				for strike < 0 {
					strike += 360
				}
				for strike >= 360 {
					strike -= 360
				}
				for rake < -180 {
					rake += 360
				}
				for rake >= 180 {
					rake -= 360
				}
				cons := 0
				for _, o := range obs {
					if o.Motion == 0 {
						continue
					}
					sign := radiationSign(strike, dip, rake, o.AzimuthDeg, o.TakeoffDeg)
					if sign == o.Motion {
						cons++
					}
				}
				if cons > best.NConsistent {
					best.NConsistent = cons
					best.Strike = strike
					best.Dip = dip
					best.Rake = rake
				}
			}
		}
	}
	best.Strike = roundTo(best.Strike, 1)
	best.Dip = roundTo(best.Dip, 1)
	best.Rake = roundTo(best.Rake, 1)
	best.TAzimuth, best.TPlunge, best.BAzimuth, best.BPlunge, best.PAzimuth, best.PPlunge =
		stressAxes(best.Strike, best.Dip, best.Rake)
	return best, true
}
