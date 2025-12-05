package variables

import (
	"fmt"
)

func MuestroEnteras() {
	var intComun int
	intde32 := int32(10)
	intde64 := int64(100)

	fmt.Println("Valor de intComun:", intComun)
	fmt.Println("Valor de intde32:", intde32)
	fmt.Println("Valor de intde64:", intde64)
}
