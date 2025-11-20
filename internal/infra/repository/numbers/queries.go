package numbers

const (
	AddNumber = `
		INSERT INTO numbers (
		    value
		) VALUES ($1)
	`
	GetNumbersSorted = `
		SELECT value 
		FROM numbers 
		ORDER BY value ASC
`
)
