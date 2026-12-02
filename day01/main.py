from collections import Counter
data = [int(x) for x in open('day01/input.txt').read().splitlines()]
values = sorted(Counter(data).most_common(), key=lambda x: x[1], reverse=True)
answer1 = values[0][0] * values[1][0] * values[2][0]
print(answer1)
answer2 = values[-1][0] * values[-2][0] * values[-3][0]
print(answer2)