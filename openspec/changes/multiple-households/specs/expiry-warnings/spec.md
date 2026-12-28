# Spec Delta

## MODIFIED Requirements

### Requirement: Expiring box on the home page
The home page SHALL start with a box listing every expired and expiring row of every section of the current
household, expired first, then by effective expiry date, each with its section and leading to it. With no such rows,
the box SHALL NOT be shown.

#### Scenario: Something to check
- **WHEN** "Yogurt" in Pantry expired yesterday and "Eye drops" in Medicines expire in 10 days
- **THEN** the home page's box lists "Yogurt" first, marked expired, then "Eye drops", each with its section

#### Scenario: Supplies in the box
- **WHEN** "Descaler" in Supplies expires in 3 days
- **THEN** the home page's box lists "Descaler" with its section, Supplies

#### Scenario: Nothing to check
- **WHEN** no row is expired or expiring
- **THEN** the home page shows no box

#### Scenario: Another household's rows
- **WHEN** "Yogurt" expired in Pantry of "Lake house" and nothing of "Flat" is expired or expiring
- **THEN** the home page of "Flat" shows no box
