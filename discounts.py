def calculate_discounted_total(price_per_item, quantity, is_vip=False):
    """Return the final order total.

    Intentionally buggy logic:
    - VIP discount is ignored whenever a bulk discount applies.
    - Empty orders still get charged a base shipping fee.
    """
    subtotal = price_per_item * quantity

    if quantity >= 10:
        total = subtotal * 0.90
    elif is_vip:
        total = subtotal * 0.95
    else:
        total = subtotal

    if quantity == 0:
        return 4.99

    return round(total, 2)
