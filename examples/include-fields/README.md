# IncludeFields Example

This example demonstrates how to use `IncludeFields` to mask custom application-specific fields.

## What is IncludeFields?

`IncludeFields` allows you to specify additional field names that should **always be masked**, even if they don't match the default sensitive keywords.

## When to Use IncludeFields

Use `IncludeFields` when your application has domain-specific fields that contain sensitive data:

- **E-commerce**: `user_id`, `order_id`, `cart_id`, `customer_id`
- **Banking**: `account_number`, `transaction_id`, `routing_number`, `account_balance`
- **Healthcare**: `patient_id`, `medical_record_number`, `insurance_id`
- **General**: `ip_address`, `session_id`, `device_id`, `tracking_number`

## Running the Example

```bash
cd examples/include-fields
go run main.go
```

## What This Example Shows

### 1. E-Commerce Masking
```go
IncludeFields: []string{"user_id", "account_number", "transaction_id"}

// Result:
"user_id": "usr_********"      // Masked
"order_id": "ORD-12345"        // NOT masked (not in IncludeFields)
"credit_card": "4532-********" // Masked (default keyword)
```

### 2. Priority System
```go
ExcludedFields: []string{"internal_user_id"}

// Result:
"user_id": "usr_********"           // Masked (IncludeFields)
"internal_user_id": "internal_123"  // NOT masked (ExcludedFields overrides)
```

### 3. Combined with Default Keywords
IncludeFields works alongside default sensitive keywords:
- `password`, `token`, `api_key` → Always masked (default)
- `user_id`, `session_id` → Masked when added to IncludeFields
- Other fields → Not masked

## Expected Output

When you run this example, you'll see logs like:

```json
{
    "level": "info",
    "request_id": "req-order-001",
    "message": "Order created",
    "order_id": "ORD-12345",
    "user_id": "usr_********",          // ← Masked (IncludeFields)
    "account_number": "ACC-********",   // ← Masked (IncludeFields)
    "transaction_id": "txn_********",   // ← Masked (IncludeFields)
    "amount": 250.00,
    "credit_card": "4532-********"      // ← Masked (default keyword)
}
```

## Key Takeaways

1. ✅ **IncludeFields** masks custom fields specific to your application
2. ✅ **ExcludedFields** can override both IncludeFields and defaults
3. ✅ **Default keywords** continue to work alongside IncludeFields
4. ✅ **request_id** is always required and appears first in logs
