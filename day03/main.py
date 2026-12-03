def get_candidate_coords(grid: list[str]):
    return [
        (y, x) 
        for y in range(len(grid)) 
        for x in range(len(grid[y])) 
        if grid[y][x] == '#'
    ]

def is_part_of_square_formation(
    candidate_coords_for_c2_c3: list[tuple[int, int]],
    only_straight_lines: bool,
    c0: tuple[int, int],
    c1: tuple[int, int],
):
    # take c0-c1 as a side
    vector_c0_c1 = (c1[0] - c0[0], c1[1] - c0[1])
    if only_straight_lines and vector_c0_c1[0] != 0 and vector_c0_c1[1] != 0:
        # diagonal lines are invalid for part1
        return False
    
    # look for c0-c3 by rotating c0-c1 90deg clockwise
    vector_c0_c3 = (vector_c0_c1[1], -vector_c0_c1[0])
    c3 = (c0[0] + vector_c0_c3[0], c0[1] + vector_c0_c3[1])
    if c3 not in candidate_coords_for_c2_c3:
        return False
    
    # find c0-c1's parallel side, c3-c2
    c2 = (c3[0] + vector_c0_c1[0], c3[1] + vector_c0_c1[1])
    if c2 not in candidate_coords_for_c2_c3:
        return False
    
    # todo: consider searching for c3-c2 by enumerating remaining candidates 
    # take each later-index point as a potential c3
    # apply vector_c0_c1 to it and test for existence of c2
    # the square exists if 
    # 1. c2 exists and 
    # 2. the resulting vector_c0_c3 == vector_c1_c2

    return True

def search(candidate_coords: list[tuple[int, int]], doing_part1: bool = False):
    count = 0

    # c0 - c1
    # |     |
    # c3 - c2
    for i, c0 in enumerate(candidate_coords):
        for c1 in candidate_coords[i+1:]:
            is_valid = is_part_of_square_formation(candidate_coords[i+1:], doing_part1, c0, c1)
            if is_valid:
                count += 1
    return count


def main(filename: str):
    grid = open(filename).read().splitlines()
    candidate_coords = get_candidate_coords(grid)
    answer_p1 = search(candidate_coords, doing_part1=True)
    print(answer_p1)
    answer_p2 = search(candidate_coords, doing_part1=False)
    print(answer_p2)


# main('day03/example.txt')
main('day03/input.txt')