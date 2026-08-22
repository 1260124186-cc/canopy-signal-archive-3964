package geo

import (
	"fmt"
	"math"
	"strings"
)

type Point struct {
	Latitude   float64
	Longitude  float64
	ElevationM float64
}

func Parse(value string) (Point, error) {
	parts := strings.Split(value, ",")
	if len(parts) != 3 {
		return Point{}, fmt.Errorf("coordinate needs latitude,longitude,elevation")
	}
	var p Point
	if _, err := fmt.Sscanf(strings.TrimSpace(parts[0]), "%f", &p.Latitude); err != nil {
		return Point{}, err
	}
	if _, err := fmt.Sscanf(strings.TrimSpace(parts[1]), "%f", &p.Longitude); err != nil {
		return Point{}, err
	}
	if _, err := fmt.Sscanf(strings.TrimSpace(parts[2]), "%f", &p.ElevationM); err != nil {
		return Point{}, err
	}
	if !p.Valid() {
		return Point{}, fmt.Errorf("coordinate out of range")
	}
	return p, nil
}
func (p Point) Valid() bool {
	return p.Latitude >= -90 && p.Latitude <= 90 && p.Longitude >= -180 && p.Longitude <= 180 && p.ElevationM >= -500 && p.ElevationM <= 9000
}
func (p Point) String() string {
	return fmt.Sprintf("%.5f,%.5f,%.1f", p.Latitude, p.Longitude, p.ElevationM)
}
func (p Point) Hemisphere() string {
	north := "S"
	if p.Latitude >= 0 {
		north = "N"
	}
	east := "W"
	if p.Longitude >= 0 {
		east = "E"
	}
	return north + east
}
func (p Point) DistanceTo(other Point) float64 {
	lat1 := p.Latitude * math.Pi / 180
	lat2 := other.Latitude * math.Pi / 180
	dlat := lat2 - lat1
	dlon := (other.Longitude - p.Longitude) * math.Pi / 180
	a := math.Sin(dlat/2)*math.Sin(dlat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(dlon/2)*math.Sin(dlon/2)
	return 6371000 * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}
func (p Point) Near(other Point, meters float64) bool { return p.DistanceTo(other) <= meters }
func (p Point) WithElevation(value float64) Point     { p.ElevationM = value; return p }
func (p Point) Rounded(decimals int) Point {
	scale := math.Pow10(decimals)
	p.Latitude = math.Round(p.Latitude*scale) / scale
	p.Longitude = math.Round(p.Longitude*scale) / scale
	p.ElevationM = math.Round(p.ElevationM*scale) / scale
	return p
}
func (p Point) IsHighland() bool { return p.ElevationM >= 1500 }
func (p Point) IsCoastal() bool  { return math.Abs(p.ElevationM) < 100 }
func (p Point) Quadrant() int {
	if p.Latitude >= 0 && p.Longitude >= 0 {
		return 1
	}
	if p.Latitude >= 0 {
		return 2
	}
	if p.Longitude < 0 {
		return 3
	}
	return 4
}
func FormatBatch(points []Point) string {
	values := make([]string, 0, len(points))
	for _, p := range points {
		values = append(values, p.String())
	}
	return strings.Join(values, ";")
}
func Average(points []Point) Point {
	if len(points) == 0 {
		return Point{}
	}
	var out Point
	for _, p := range points {
		out.Latitude += p.Latitude
		out.Longitude += p.Longitude
		out.ElevationM += p.ElevationM
	}
	n := float64(len(points))
	out.Latitude /= n
	out.Longitude /= n
	out.ElevationM /= n
	return out
}
