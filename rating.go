// Package rating implements Glicko-2 rating periods for individual competitors.
// See https://www.glicko.net/glicko/glicko2.pdf for the algorithm.
package rating

import (
	"encoding/binary"
	"errors"
	"math"
	"sync"
)

// Public Constant for rating value
const (
	InitialStrength  = 1500.0
	InitialDeviation = 350.0
	// InitialVolatility is the conventional starting volatility.
	InitialVolatility = 0.06
	// DefaultTau is a typical system volatility constraint.
	DefaultTau = 0.5
)

const (
	//rating <=> glicko2 scale deviation convart rate
	convartRate = 173.7178
	//rating center value
	centerValue = 1500.0
	//start deviation
	startPhi = InitialDeviation / convartRate
	//x ~ N(0,1), this value is z when P(-z <= x <= z) = 0.95
	zscore95 = 1.96

	//iterative algorithm truncates with this number
	iterationLimit = 1000
	//end condition of iterative algorithm
	epsiron = 0.000001

	//ScoreWin is Score when winning an opponent.
	ScoreWin = float64(1.0)
	//ScoreLose is Score when losing to an opponent.
	ScoreLose = float64(0.0)
	//ScoreDraw is Score when tied to an opponent.
	ScoreDraw = float64(0.5)
)

// Rating is an immutable Glicko-2 rating value. Construct it with New or Default.
// The zero value is not a playable rating; its volatility is zero.
type Rating struct {
	mu    float64 // strength on the Glicko-2 scale
	phi   float64 // rating deviation on the Glicko-2 scale
	sigma float64 // volatility
}

// NewVolatility estimates the volatility needed to grow an RD of start up to
// InitialDeviation over count inactive periods. For compatibility, count <= 0
// uses one period starting from zero RD. Use start between 0 and InitialDeviation.
func NewVolatility(start, count float64) float64 {
	if count <= 0 {
		//Note: If count is 0 or less
		// if there is a non-match rating period,
		// it is considered to be set with the intention of returning to the initial deviation immediately.
		// So, the deviation is 0 and the required period is 1.0
		return NewVolatility(0.0, 1.0)
	}

	return nthFloor(
		math.Sqrt(
			(math.Pow(startPhi, 2)-math.Pow(start/convartRate, 2))/count,
		),
		6,
	)
}

// New constructs a rating from its conventional strength, RD and volatility.
// Use Validate to detect invalid values.
func New(strength, deviation, volatility float64) Rating {
	return Rating{
		mu:    (strength - centerValue) / convartRate,
		phi:   deviation / convartRate,
		sigma: volatility,
	}
}

// Average aggregates independent ratings using the mean strength, combined RD
// of the mean, and mean volatility. It is a team heuristic, not standard Glicko-2.
// An empty slice returns an invalid rating.
func Average(ratings []Rating) Rating {
	totalMu := 0.0
	totalSqPhi := 0.0
	totalSigma := 0.0
	length := float64(len(ratings))
	sqLen := math.Pow(length, 2)
	for _, r := range ratings {
		totalMu += r.mu
		totalSqPhi += math.Pow(r.phi, 2)
		totalSigma += r.sigma
	}
	return Rating{
		mu:    totalMu / length,
		phi:   math.Sqrt(totalSqPhi / sqLen),
		sigma: totalSigma / length,
	}
}

// Default returns a rating at the conventional initial strength and RD.
func Default(volatility float64) Rating {
	return New(InitialStrength, InitialDeviation, volatility)
}

// Values returns strength, deviation and volatility without display truncation.
func (r Rating) Values() (strength, deviation, volatility float64) {
	return r.mu*convartRate + centerValue, r.phi * convartRate, r.sigma
}

// Validate checks whether r can be used as a player's rating.
func (r Rating) Validate() error {
	strength, rd, _ := r.Values()
	if !finite(strength) || !finite(rd) || r.phi < 0 || !finite(r.sigma) || r.sigma <= 0 {
		return errors.New("rating: strength and deviation must be finite, deviation nonnegative, and volatility finite and positive")
	}
	return nil
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// Strength returns the strength truncated to two decimal places.
func (r Rating) Strength() float64 {
	return nthFloor(r.mu*convartRate+centerValue, 2)
}

// Deviation returns the rating deviation truncated to two decimal places.
func (r Rating) Deviation() float64 {
	return nthFloor(r.phi*convartRate, 2)
}

// Volatility returns the volatility truncated to six decimal places.
func (r Rating) Volatility() float64 {
	return nthFloor(r.sigma, 6)
}

// Interval returns an approximate 95% interval using the displayed strength and twice the displayed RD.
func (r Rating) Interval() (float64, float64) {
	s := r.Strength()
	rd2 := r.Deviation() * 2
	return s - rd2, s + rd2
}

// IsDifferent is a function to check the significance of Rating
func (r Rating) IsDifferent(o Rating) bool {
	y := r.mu - o.mu
	z := y / math.Hypot(r.phi, o.phi)
	if math.Abs(z) > zscore95 {
		return true
	}
	return false
}

// IsStronger is checker function. this rating r is storonger than rating o.
func (r Rating) IsStronger(o Rating) bool {
	if r.mu <= o.mu {
		return false
	}
	return r.IsDifferent(o)
}

// IsWeeker is checker function. this rating r is weeker than rating o.
// Deprecated: use IsWeaker.
func (r Rating) IsWeeker(o Rating) bool { return r.IsWeaker(o) }

// IsWeaker reports whether r is significantly weaker than o.
func (r Rating) IsWeaker(o Rating) bool {
	if r.mu >= o.mu {
		return false
	}
	return r.IsDifferent(o)
}

// WinProb estimates the winning probability using both players’ deviations.
// This symmetric heuristic differs from the expected score in the Glicko-2 update.
func (r Rating) WinProb(o Rating) float64 {
	return nthFloor(fE(r.mu, o.mu, math.Hypot(r.phi, o.phi)), 4)
}

func float64ToByte(float float64) []byte {
	bits := math.Float64bits(float)
	bytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(bytes, bits)

	return bytes
}

func byteToFloat64(bytes []byte) float64 {
	bits := binary.LittleEndian.Uint64(bytes)

	return math.Float64frombits(bits)
}

const ratingBinaryVersion byte = 1

// MarshalBinary implements the encoding.BinaryMarshaler interface.
func (r Rating) MarshalBinary() ([]byte, error) {
	b := make([]byte, 0, 25)
	b = append(b, ratingBinaryVersion)
	b = append(b, float64ToByte(r.mu)...)
	b = append(b, float64ToByte(r.phi)...)
	b = append(b, float64ToByte(r.sigma)...)
	return b, nil
}

// UnmarshalBinary implements the encoding.BinaryUnmarshaler interface.
func (r *Rating) UnmarshalBinary(data []byte) error {
	buf := data
	if len(buf) == 0 {
		return errors.New("Rating.UnmarshalBinary: no data")
	}

	if buf[0] != ratingBinaryVersion {
		return errors.New("Rating.UnmarshalBinary: unsupported version")
	}

	if len(buf) != 25 {
		return errors.New("Rating.UnmarshalBinary: invalid length")
	}

	r.mu = byteToFloat64(buf[1:9])
	r.phi = byteToFloat64(buf[9:17])
	r.sigma = byteToFloat64(buf[17:25])
	return nil
}

// MarshalJSON implements the json.Marshaler interface.
// The rating is a quoted string in Default format
func (r Rating) MarshalJSON() ([]byte, error) {
	b := make([]byte, 0, len(DefaultFormat)+2)
	b = append(b, '"')
	b = r.AppendFormat(b, DefaultFormat)
	b = append(b, '"')
	return b, nil
}

// UnmarshalJSON implements the json.Unmarshaler interface.
// The rating is expected to be a quoted string in Default format.
func (r *Rating) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	parsed, err := Parse(`"`+DefaultFormat+`"`, string(data))
	if err == nil {
		*r = parsed
	}
	return err
}

// MarshalText implements the encoding.TextMarshaler interface.
// The rating is formatted in Default Format.
func (r Rating) MarshalText() ([]byte, error) {
	b := make([]byte, 0, len(DefaultFormat))
	return r.AppendFormat(b, DefaultFormat), nil
}

// UnmarshalText implements the encoding.TextUnmarshaler interface.
// The rating is expected to be in Default Format.
func (r *Rating) UnmarshalText(data []byte) error {
	parsed, err := Parse(DefaultFormat, string(data))
	if err == nil {
		*r = parsed
	}
	return err
}

// Update calculates one rating period from opponents’ start-of-period ratings.
// Empty inputs advance an inactive period. On error it returns the original rating.
func (r Rating) Update(opponents []Rating, scores []float64, tau float64) (Rating, error) {
	if len(opponents) != len(scores) {
		return r, errors.New("opponents and scores length missmatch")
	}
	e := NewEstimated(r)
	for i := 0; i < len(opponents); i++ {
		if err := e.ApplyMatch(opponents[i], scores[i]); err != nil {
			return r, err
		}
	}
	if err := e.Fix(tau); err != nil {
		return r, err
	}
	return e.Fixed, nil
}

// Estimated accumulates results from one rating period. It must not be copied
// after first use. Its methods synchronize access; callers accessing exported
// fields directly must hold its mutex if other goroutines may use it.
type Estimated struct {
	sync.Mutex
	// in ref[1], this value is v^-1
	Accuracy float64 `json:"accuracy" db:"accuracy"`
	// in ref[1], this value is delta
	Improvement float64 `json:"improvement" db:"improvement"`
	// base fixed rating
	Fixed Rating `json:"fixed" db:"fixed"`
}

// NewEstimated is initial estimated value constractor
func NewEstimated(rating Rating) *Estimated {
	return &Estimated{
		Accuracy:    0.0,
		Improvement: 0.0,
		Fixed:       rating,
	}
}

// ApplyMatch reflects match results in the training estimates.
func (e *Estimated) ApplyMatch(opponent Rating, score float64) error {
	e.Lock()
	defer e.Unlock()
	if err := e.Fixed.Validate(); err != nil {
		return err
	}
	if !finite(score) || score < 0 || score > 1 {
		return errors.New("rating: score must be finite and between 0 and 1")
	}
	if !finite(opponent.mu) || !finite(opponent.phi) || opponent.phi < 0 {
		return errors.New("rating: invalid opponent strength or deviation")
	}
	if !e.validEstimate() {
		return errors.New("rating: invalid period estimate")
	}
	g := fg(opponent.phi)
	z := g * (e.Fixed.mu - opponent.mu)
	// Compute both tails independently to avoid cancellation for heavy favorites.
	p, q := logistic(z), logistic(-z)
	accuracy := e.Accuracy + g*g*p*q
	residual := score - p
	if z > 0 {
		residual = (score - 1) + q
	}
	sum := e.Improvement*e.Accuracy + g*residual
	if accuracy <= 0 || !finite(accuracy) || !finite(sum/accuracy) {
		return errors.New("rating: match is outside numerical range")
	}
	e.Accuracy, e.Improvement = accuracy, sum/accuracy
	return nil
}

func (e *Estimated) validEstimate() bool {
	return finite(e.Accuracy) && e.Accuracy >= 0 && finite(e.Improvement) &&
		finite(e.Accuracy*e.Improvement) && (e.Accuracy != 0 || e.Improvement == 0)
}

// Rating returns a provisional estimate using the current volatility.
// The estimate is not a finalized rating period.
func (e *Estimated) Rating() Rating {
	e.Lock()
	defer e.Unlock()
	if e.Accuracy == 0 {
		return e.Fixed
	}
	return e.computeRating(e.Fixed.sigma)
}

func (e *Estimated) computeRating(sigma float64) Rating {
	phiStar := math.Hypot(e.Fixed.phi, sigma)
	if e.Accuracy == 0 {
		return Rating{e.Fixed.mu, phiStar, sigma}
	}
	phi := 1 / math.Hypot(1/phiStar, math.Sqrt(e.Accuracy))
	return Rating{e.Fixed.mu + phi*phi*(e.Improvement*e.Accuracy), phi, sigma}
}

// Fix ends the current rating period and clears its match statistics on success.
// Tau must be positive and finite; 0.3 to 1.2 is a typical range.
// An empty period increases deviation without changing strength or volatility.
// On error the estimate remains unchanged.
func (e *Estimated) Fix(tau float64) error {
	e.Lock()
	defer e.Unlock()
	if !finite(tau) || tau <= 0 || !finite(tau*tau) || tau*tau == 0 {
		return errors.New("rating: tau must be finite and positive")
	}
	if err := e.Fixed.Validate(); err != nil {
		return err
	}
	if !e.validEstimate() {
		return errors.New("rating: invalid period estimate")
	}
	sigma := e.Fixed.sigma
	if e.Accuracy > 0 {
		var err error
		sigma, err = solveVolatility(e, tau)
		if err != nil {
			return err
		}
	}
	next := e.computeRating(sigma)
	if err := next.Validate(); err != nil {
		return err
	}
	e.Fixed, e.Accuracy, e.Improvement = next, 0, 0
	return nil
}

// solveVolatility implements step 5 of Glickman's 2022 specification,
// with a bounded Illinois root search and explicit numerical failure.
func solveVolatility(e *Estimated, tau float64) (float64, error) {
	a := 2 * math.Log(e.Fixed.sigma)
	v := 1 / e.Accuracy
	delta2 := e.Improvement * e.Improvement
	base := e.Fixed.phi*e.Fixed.phi + v
	failed := errors.New("rating: volatility solver did not converge")
	if !finite(base) || !finite(delta2) {
		return 0, failed
	}
	f := func(x float64) float64 {
		ex := math.Exp(x)
		d := base + ex
		// Algebraically equivalent to exp(x)*(delta²-base-exp(x))/(2*(base+exp(x))²).
		return 0.5*(ex/d)*(delta2/d-1) - (x-a)/(tau*tau)
	}
	A, B := a, a
	fa := f(A)
	if !finite(fa) {
		return 0, failed
	}
	if fa == 0 {
		return e.Fixed.sigma, nil
	}
	if delta2 > base {
		B = math.Log(delta2 - base)
	} else {
		for k := 1; k <= iterationLimit; k++ {
			B = a - float64(k)*tau
			if f(B) >= 0 {
				break
			}
		}
	}
	fb := f(B)
	if !finite(fb) || (fa != 0 && fb != 0 && math.Signbit(fa) == math.Signbit(fb)) {
		return 0, failed
	}
	for i := 0; i < iterationLimit; i++ {
		if fb == 0 {
			A = B
			break
		}
		if math.Abs(B-A) <= epsiron {
			break
		}
		C := A + (A-B)*(fa/(fb-fa))
		fc := f(C)
		if !finite(C) || !finite(fc) {
			return 0, failed
		}
		if math.Signbit(fb) != math.Signbit(fc) {
			A, fa = B, fb
		} else {
			fa /= 2
		}
		B, fb = C, fc
		if fc == 0 {
			A = B
			break
		}
	}
	if math.Abs(B-A) > epsiron {
		return 0, failed
	}
	sigma := math.Exp(A / 2)
	if !finite(sigma) || sigma <= 0 {
		return 0, failed
	}
	return sigma, nil
}

// Truncate at n decimal places
func nthFloor(x float64, ref float64) float64 {
	shift := math.Pow(10, ref)
	return math.Trunc(x*shift) / shift
}

// fE is internal function E( score | mu, mu_j, phi_j)
func fE(mu, muOppo, phiOppo float64) float64 {
	return logistic(fg(phiOppo) * (mu - muOppo))
}

// fg is internal function g(phi)
func fg(phi float64) float64 {
	return 1 / math.Hypot(1, math.Sqrt(3)/math.Pi*phi)
}

func logistic(z float64) float64 {
	if z >= 0 {
		return 1 / (1 + math.Exp(-z))
	}
	t := math.Exp(z)
	return t / (1 + t)
}
