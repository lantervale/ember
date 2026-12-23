//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/rules"

// Sheet is a parsed stylesheet, as the cascade reads it. SheetText writes it
// back.
type Sheet = rules.Sheet

// anonymous begins the name a layer without one goes by.
const anonymous = "\x00"
