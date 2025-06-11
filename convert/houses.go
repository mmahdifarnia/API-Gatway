package convert

func ConvertHousesPBToGQL(houses []uint32) []uint8 {
	housesGQL := make([]uint8, len(houses))
	for j, house := range houses {
		housesGQL[j] = uint8(house)
	}
	return housesGQL
}
