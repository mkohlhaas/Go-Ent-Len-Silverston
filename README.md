# Party-Learn

A Go + Ent implementation of **Len Silverston's Party Model** extended with Siebel-inspired enterprise domains — Organization/Position, Product/Pricing, Assets, Activities, Service Requests, and Quotes/Orders.

## The Party Model

Instead of separate tables for Customer, Employee, Supplier, Vendor, etc., the Party Model treats every person or organization as a single **Party**. A party can play multiple **Roles** (customer, employee, vendor) and participate in multiple **Relationships** (employs, subsidiary_of, partner_of) with other parties.

This project extends the core Party Model with Siebel-style domains:

| Domain | Entities | Siebel Counterpart |
|---|---|---|
| Party | Party, PartyPerson, PartyOrg, PartyRel, Role | S_PARTY, S_CONTACT, S_ORG_EXT, S_RELATION, S_POSTN_CON |
| Organization | OrganizationUnit, Position, PositionAssignment | S_ORG_EXT, S_DIVISION, S_BU, S_POSTN |
| Product | ProductCategory, Product, PriceList, PriceListItem | S_PROD_CAT, S_PRODUCT, S_PRICE_LIST, S_PRICE_LIST_ITEM |
| Asset | Asset | S_ASSET |
| Activity | Activity, ActivityParty | S_ACTION, S_ACT_EMP |
| Service | ServiceRequest | S_SRV_REQ |
| Sales | Quote, QuoteItem, Order, OrderItem | S_QUOTE, S_QUOTE_ITEM, S_ORDER, S_ORDER_ITEM |

## Project Structure

```
Party-Learn/
├── go.mod                          # Go module definition
├── main.go                         # Demo — all domains
├── README.md                       # This file
├── docs/
│   └── er-diagram.mmd              # Entity Relationship Diagram (Mermaid)
└── ent/
    ├── mixin/
    │   └── base.go                 # BaseMixin: created_at/updated_at
    ├── schema/
    │   ├── party.go                # Base Party entity
    │   ├── party_person.go         # Person subtype
    │   ├── party_org.go            # Organization subtype
    │   ├── party_rel.go            # Party-to-party relationships
    │   ├── role.go                 # Party roles
    │   ├── org_unit.go             # Division / BU / department
    │   ├── position.go             # Job position (reporting hierarchy)
    │   ├── position_assignment.go  # Person assigned to position
    │   ├── product_category.go     # Product category (hierarchical)
    │   ├── product.go              # Sellable product
    │   ├── price_list.go           # Price list
    │   ├── price_list_item.go      # Product price in a list
    │   ├── asset.go                # Installed-base asset
    │   ├── activity.go             # Task / call / meeting / email
    │   ├── activity_party.go       # Parties involved in activity
    │   ├── service_request.go      # Service ticket / case
    │   ├── quote.go                # Sales quote
    │   ├── quote_item.go           # Quote line item
    │   ├── order.go                # Sales order
    │   └── order_item.go           # Order line item
    └── (generated Ent code)
```

## Entity Relationship Diagram

```mermaid
erDiagram
    Party ||--|| PartyPerson : "person"
    Party ||--|| PartyOrg : "org"
    Party ||--o{ PartyRel : "rels_from"
    Party ||--o{ PartyRel : "rels_to"
    Party ||--o{ Role : "roles"
    Party }o--o{ OrganizationUnit : "org_units"
    Party }o--o{ Position : "positions"
    Party }o--o{ Asset : "assets"
    Party }o--o{ ServiceRequest : "customers"
    Party }o--o{ ServiceRequest : "owners"
    Party }o--o{ Quote : "accounts"
    Party }o--o{ Quote : "sales_reps"
    Party }o--o{ Order : "accounts"
    PartyPerson }o--|| Party : "party"
    PartyOrg }o--|| Party : "party"
    PartyRel }o--|| Party : "from_party"
    PartyRel }o--|| Party : "to_party"
    Role }o--|| Party : "party"
    PositionAssignment }o--|| Party : "party"
    ActivityParty }o--|| Party : "party"
    Activity }o--|| Party : "owner"
    ServiceRequest }o--|| Party : "customer"
    Quote }o--|| Party : "account"
    Order }o--|| Party : "account"

    OrganizationUnit ||--|| OrganizationUnit : "parent"
    OrganizationUnit }o--o{ OrganizationUnit : "children"
    OrganizationUnit }o--o{ Position : "positions"

    Position ||--|| Position : "parent"
    Position }o--o{ Position : "children"
    Position }o--|| OrganizationUnit : "org_unit"
    Position }o--o{ PositionAssignment : "assignments"

    PositionAssignment }o--|| Position : "position"

    ProductCategory ||--|| ProductCategory : "parent"
    ProductCategory }o--o{ ProductCategory : "children"
    ProductCategory }o--o{ Product : "products"

    Product }o--o{ PriceListItem : "price_items"
    Product }o--o{ Asset : "assets"
    Product }o--o{ QuoteItem : "items"
    Product }o--o{ OrderItem : "items"

    PriceList }o--o{ PriceListItem : "items"

    PriceListItem }o--|| PriceList : "price_list"
    PriceListItem }o--|| Product : "product"

    Asset }o--|| Product : "product"
    Asset }o--|| Party : "owner"

    Activity }o--|| ServiceRequest : "service_request"
    Activity }o--o{ ActivityParty : "activity_parties"

    ActivityParty }o--|| Activity : "activity"

    ServiceRequest }o--|| Asset : "asset"
    ServiceRequest }o--|| OrganizationUnit : "org_unit"
    ServiceRequest }o--o{ Activity : "activities"

    Quote }o--|| PriceList : "price_list"
    Quote }o--o{ QuoteItem : "items"

    QuoteItem }o--|| Quote : "quote"
    QuoteItem }o--|| Product : "product"

    Order }o--o{ OrderItem : "items"

    OrderItem }o--|| Order : "order"
    OrderItem }o--|| Product : "product"
    OrderItem }o--|| Asset : "asset"
```

### How to read this diagram

- **Left → Right** = relationship direction in the Mermaid source (visual position is auto-laid-out by Mermaid).
- **Cardinality markers** (multiplicity):

| Marker | Meaning |
|---|---|
| `||` | exactly one |
| `o{` | zero or many |
| `}o` | zero or one (optional) |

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
=== Siebel-Inspired Party Model on Ent ===

--- 1. PARTIES ---
Party: Acme Corporation (id=1, type=organization)
Party: John Doe (id=2, type=person)

--- 2. ORGANIZATION & POSITION ---
PartyOrg: Acme Corporation Ltd (tax_id=US-12345678)
OrgUnit: Sales Division (code=DIV-SALES)
OrgUnit: North America Sales (code=DEPT-NA-SALES)
Position: Regional Sales Manager (code=POS-RM-001, level=3)
PartyPerson: John Doe (email=john.doe@example.com)
PositionAssignment: primary=true

--- 3. PRODUCTS & PRICING ---
ProductCategory: Hardware (code=CAT-HW)
Product: UltraBook X1 (code=PROD-UBX1, price=1299.99)
PriceList: Standard Price List 2026 (code=PL-2026-STD)
PriceListItem: price=1199.00

--- 4. ASSETS ---
Asset: John's laptop (serial=SN-UBX1-00123, status=active)

--- 5. ACTIVITIES ---
Activity: Follow-up call with Acme (type=call, priority=high)

--- 6. SERVICE REQUEST ---
ServiceRequest: SR-2026-001 (type=problem, severity=2)

--- 7. QUOTE & ORDER ---
Quote: Q1 Renewal Quote (number=Q-2026-001, total=1199.00)
QuoteItem: qty=1, unit=1199.00, total=1199.00
Order: Q1 Renewal Order (number=ORD-2026-001, total=1199.00)
OrderItem: qty=1, fulfillment=pending

--- 8. ROLES ---
Role: customer (context=region_north, primary=true)

=== Demo complete ===
```

## Resources

- **Len Silverston's Party Model:** *The Data Model Resource Book, Vol. 1*
- **Siebel Data Model:** Oracle Siebel Enterprise Server (proprietary)
- **Ent Documentation:** https://entgo.io
- **Ent GitHub:** https://github.com/ent/ent
