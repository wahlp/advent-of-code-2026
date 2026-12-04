import itertools

def parse_barcode(s: str) -> str:
    shortest_valid_instruction_len = max(len(set(s) - set('?')), 1)
    longest_valid_instruction_len = len(s)
    for n in range(shortest_valid_instruction_len, longest_valid_instruction_len + 1):
        instruction = try_pattern_with_len_n(s, n)
        if instruction != '':
            return instruction

    # should not reach this
    raise Exception

def try_pattern_with_len_n(s: str, n: int) -> str:
    batches = list(itertools.batched(s, n))
    solution_str = ''
    for pos in range(n):
        pos_n_chars = [
            batch[pos] if pos < len(batch) else '?'
            for batch in batches
        ]
        if len(set(pos_n_chars) - set('?')) >= 2:
            # invalid solution
            return ''
        # valid solution found for this position char
        # 1 char + ?
        
        # use that 1 char and build the solution string
        enforced_char = [x for x in pos_n_chars if x != '?']
        # could be all ?s, in that case just default to 'r'
        valid_char = enforced_char[0] if enforced_char else 'r'
        solution_str += valid_char
    return solution_str


def main(filename: str):
    barcodes = open(filename).read().splitlines()

    answer_p1 = 0
    for barcode in barcodes:
        instruction = parse_barcode(barcode)
        answer_p1 += len(instruction)
    print(answer_p1)


    answer_p2 = 0
    instruction_p2 = parse_barcode(''.join(barcodes))
    answer_p2 = len(instruction_p2)
    print(answer_p2)


# main('day04/example.txt')
main('day04/input.txt')