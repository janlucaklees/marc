# November at the bakery

We baked **4,812 loaves**, 9 % more than in October. The new oven paid off sooner than planned, and the sourdough is now the best seller.

## What went well

- The night shift is fully staffed again.
- Returns fell from 6 % to 4 %.
- Three cafés in the neighbourhood order with us now.
- The new counter shortened the queue in the morning.

## What went wrong

The flour delivery was late twice. We borrowed 80 kg from the bakery next door and gave it back a day later.

The old mixer broke down on the 14th. The repair took two days, and we kneaded by hand until then. Nobody wants to do that again, so we now have a contract with a repair service that comes within four hours.

> We need a second supplier before Christmas.

## Sales

| Product      | October | November | Change |
| ------------ | ------: | -------: | -----: |
| Sourdough    |   1,020 |    1,316 |  +29 % |
| Rye bread    |     890 |      902 |   +1 % |
| Spelt bread  |     610 |      655 |   +7 % |
| Baguette     |     540 |      571 |   +6 % |
| Walnut bread |     402 |      418 |   +4 % |
| Potato bread |     365 |      371 |   +2 % |
| Seeded rolls |     298 |      296 |   −1 % |
| Milk rolls   |     290 |      283 |   −2 % |

## Waste

We threw away 193 loaves. Most of them were left over on Mondays, so we bake less on that day from now on.

```python
def loaves_for(weekday, average):
    return round(average * (0.8 if weekday == "Monday" else 1.0))
```

## Next month

1. Find the second flour supplier.
2. Try the Christmas stollen on two weekends.
3. Open an hour earlier on Saturdays and see who comes.
