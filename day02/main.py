def get_distance(sequence: str):
    source = "roygbv"
    total = 0
    prev_char = "r"
    for char in sequence:
        index = source.index(prev_char)
        source_rotated = source[index+1:] + source[:index+1]
        dist = source_rotated.index(char) + 1
        total += dist
        prev_char = char
    return total

# part 1
data = open('day02/input.txt').read().strip()
print(get_distance(data))

# part 2
optimal_string = ''.join(data.count(c) * c for c in "rvbgyo")
print(get_distance(optimal_string))