# Party-Learn

A Go + Ent implementation of **Len Silverston's Party Model** — the foundational data modeling pattern behind Siebel CRM and many enterprise systems.

## The Party Model

Instead of separate tables for Customer, Employee, Supplier, Vendor, etc., the Party Model treats every person or organization as a single **Party**. A party can play multiple **Roles** (customer, employee, vendor) and participate in multiple **Relationships** (employs, subsidiary_of, partner_of, manages) with other parties.

This avoids the "customer/vendor/employee table explosion" problem and naturally handles hierarchies, subsidiaries, and many-to-many party-to-party links.

## Project Structure

```
Party-Learn/
├── go.mod                          # Go module definition
├── main.go                         # Demo — creates parties, extensions, relationships, roles
├── README.md                       # This file
├── docs/
│   └── er-diagram.mmd              # Entity Relationship Diagram (Mermaid)
├── ent/
│   ├── mixin/
│   │   └── base.go                 # BaseMixin: created_at/updated_at timestamps
│   ├── schema/
│   │   ├── party.go                # Base Party entity (Silverston's PARTY)
│   │   ├── party_person.go         # Person subtype (PARTY_PERSON)
│   │   ├── party_org.go            # Organization subtype (PARTY_ORGANIZATION)
│   │   ├── party_rel.go            # Party-to-party relationships (PARTY_RELATIONSHIP)
│   │   └── role.go                 # Party roles (PARTY_ROLE)
│   └── (generated Ent code)
```

## Entity Relationship Diagram

```mermaid
erDiagram
    Party ||--|| PartyPerson : "person"
    Party ||--|| PartyOrg : "org"
    Party ||--o{ PartyRel : "rels_from"
    Party ||--o{ PartyRel : "rels_to"
    Party ||--o{ Role : "roles"

    Party {
        int id PK
        string name
        string type "person | organization"
        datetime created_at
        datetime updated_at
    }
    PartyPerson {
        int id PK
        string first_name
        string last_name
        string email UK
        string phone
        datetime date_of_birth
        datetime created_at
        datetime updated_at
    }
    PartyOrg {
        int id PK
        string legal_name
        string tax_id UK
        string industry
        string website
        datetime created_at
        datetime updated_at
    }
    PartyRel {
        int id PK
        string relationship_type
        datetime start_date
        datetime end_date
        text notes
        datetime created_at
        datetime updated_at
    }
    Role {
        int id PK
        string role_type "customer | employee | vendor | supplier"
        string context
        bool is_primary
        datetime start_date
        datetime end_date
        datetime created_at
        datetime updated_at
    }
```

### How to read this diagram

- **Left → Right** = relationship direction in the Mermaid source (visual position is auto-laid-out by Mermaid).
- **`"X / Y"`** labels show the edge name on each side of the relationship.
- **Cardinality markers** (multiplicity):

| Marker | Meaning |
|---|---|
| `||` | exactly one |
| `o{` | zero or many |
| `}o` | zero or one (optional) |

## Schema Entities

| Entity | Silverston Counterpart | Description |
|---|---|---|
| `Party` | PARTY | Base entity — any person or organization |
| `PartyPerson` | PARTY_PERSON | Person-specific attributes (1:1 extension of Party) |
| `PartyOrg` | PARTY_ORGANIZATION | Organization-specific attributes (1:1 extension of Party) |
| `PartyRel` | PARTY_RELATIONSHIP | Relationship between two parties (employs, subsidiary_of, etc.) |
| `Role` | PARTY_ROLE | A role a party plays (customer, employee, vendor, etc.) |

## Prerequisites

- **Go 1.27.4+** — system Go 1.27.5 works out of the box.
- A `replace golang.org/x/tools v0.30.0 => golang.org/x/tools v0.53.0` directive in `go.mod` keeps the Ent code generator compatible on newer toolchains.

## Setup & Run

### 1. Install the Ent CLI (Go 1.26.11 for codegen)

The `ent` code generator has a known incompatibility with Go 1.27. Use Go 1.26.11 for code generation:

```bash
go install golang.org/dl/go1.26.11@latest
go1.26.11 download
```

### 2. Generate Ent Code

Regenerate whenever you change schemas in `ent/schema/`:

```bash
PATH="/home/schmidh/sdk/go1.26.11/bin:$PATH" \
  ent generate ./ent/schema
```

### 3. Run the Demo

```bash
rm -f party-learn.db
go run .
```

### Sample Output

```
=== Silverston Party Model on Ent ===

--- 1. PARTIES ---
created party: Acme Corporation (id=1, type=organization)
created party: Widget Co (id=2, type=organization)
created party: John Doe (id=3, type=person)
created party: Jane Smith (id=4, type=person)

--- 2. SUBTYPE EXTENSIONS ---
created org extension: Acme Corporation Ltd (tax_id=US-12345678, party=Acme Corporation)
created person extension: John Doe (email=john.doe@example.com, party=John Doe)
created person extension: Jane Smith (email=jane.smith@example.com, party=Jane Smith)

--- 3. PARTY RELATIONSHIPS ---
relationship: Acme Corporation employs John Doe (rel_id=1)
relationship: Widget Co subsidiary_of Acme Corporation (rel_id=2)

--- 4. ROLES ---
role: Acme Corporation is customer (context=region_north, primary=true)
role: John Doe is employee (context=engineering, primary=true)
role: Widget Co is vendor (context=supplies, primary=false)

--- 5. QUERY PARTY GRAPH ---
organizations (2):
  - Acme Corporation (id=1)
  - Widget Co (id=2)
John's roles (1):
  - employee (context=engineering)
Acme employs (1):
  - John Doe (id=3)

=== Party Model demo complete ===
```

## Resources

- **Len Silverston's Party Model:** *The Data Model Resource Book, Vol. 1*
- **Ent Documentation:** https://entgo.io
- **Ent GitHub:** https://github.com/ent/ent
