from itertools import product

def eval_combo(combo: list[str]) -> int:
    result = '0'
    for button in combo:
        if (button == ''):
            # inaction
            continue

        # # remove square brackets
        # value = button[1:-1]

        if ('*' in button):
            button_result = int(result) * int(button[2])
        elif ('/' in button): 
            button_result = int(result) // int(button[2])
        elif ('->' in button):
            button_result = result.replace(button[1], button[-2])
        elif ('oct' in button):
            button_result = format(int(result), 'o')
        elif ('bksp' in button):
            if len(result) == 1:
                button_result = 0
            else:
                button_result = result[:-1]
        else:
            # plain number like [9]
            if result == '0':
                button_result = button[1]
            else:
                button_result = result + button[1] 
        result = str(button_result)
    return int(result)

def solve(buttons: list[str]):
    # include "no buttons pressed" as an action
    combos = product([*buttons, ''], repeat=3)

    results = set()
    for combo in combos:
        # invalidate permutation if inaction separates actions
        if '' in combo:
            first_inaction_index = list(combo).index('')
            if (
                first_inaction_index + 1 < len(combo)
                and combo[first_inaction_index + 1] != ''
            ):
                continue

        result = eval_combo(combo)
        results.add(result)
    # print(sorted(results))
    answer_p1 = sum(results)
    print(answer_p1)


def main(filename: str):
    buttons = open(filename).read().split(' ')
    answer_p1 = solve(buttons)

# main('day05/example.txt')
main('day05/input.txt')