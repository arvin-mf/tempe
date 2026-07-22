# Tempe CLI

**Tempe** is a simple Command Line Interface (CLI) tool for generating Go component boilerplate (such as services, controllers, repositories, etc.) consistently and in accordance with idiomatic Go standards.

---

## Key Features

- Automatic Input Sanitization: Converts spaced or randomly formatted input strings into clean PascalCase and camelCase formats.
- Interface Support: Optionally generates a public interface alongside its private struct implementation.
- Strict & Safe Validation:
  - Rejects illegal characters and package names that collide with Go Reserved Keywords (e.g., interface, struct, func).
  - Ensures package names do not start with _ to prevent them from being ignored by go build.
  - Automatically sanitizes package names to full lowercase following standard Go conventions.

---


## Usage

### Available Flags

| Flag | Short | Description | Example |
| :--- | :--- | :--- | :--- |
| --name | -n | Component name (Required) | "user" or "payment method" |
| --pkg | -p | Go package name (Optional, defaults to component type) | "service" |
| --interface | -i | Generate public interface & constructor | true / false |

---

## Generated Output Example

Running the following command:

```
tempe service -n "payment method" -p "srv" --interface
```

Will generate a file named `paymentmethod_service.go` in your current directory with the following contents:

```
package srv

type PaymentMethodService interface {
	// now code!
}

type paymentMethodService struct {
	// keep going!
}

func NewPaymentMethodService() PaymentMethodService {
	return &paymentMethodService{}
}
```

---

## Input & Sanitization Rules

| Field | Convention / Rule |
| :--- | :--- |
| Name | Must start with a letter. Allows numbers, spaces, `-`, or `_`. Converted to PascalCase / camelCase. |
| Type | Must start with a letter. Allows numbers, spaces, `-`, or `_`. Converted to PascalCase. |
| Package | Must be lowercase. Only allows `a-z`, `0-9`, and `_`. Disallows Go Reserved Keywords and leading `_`. |

---

## License

Distributed under the MIT License. See `LICENSE` for more information.