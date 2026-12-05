import queue
from itertools import product

def eval_combo(combo: list[str]) -> int:
    result = '0'
    for button in combo:
        if (button == ''):
            # inaction
            continue
        result = apply_button(result, button)
    return int(result)

def solve_p1(buttons: list[str]):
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
    
    answer_p1 = sum(results)
    return answer_p1


def apply_button(current: str, button: str) -> str:
    if '*' in button:
        result = int(current) * int(button[2])
    elif '/' in button:
        result = int(current) // int(button[2])
    elif '->' in button:
        result = current.replace(button[1], button[-2])
    elif 'oct' in button:
        result = format(int(current), 'o')
    elif 'bksp' in button:
        if len(current) == 1:
            result = 0
        else:
            result = current[:-1]
    else:
        # plain number like [9]
        if current == '0':
            result = button[1]
        else:
            result = current + button[1] 
    return str(result)


def solve_p2(buttons: list[str]):
    reachable_numbers = []
    
    q = queue.Queue()
    q.put('0')

    # from known reachable numbers
    # apply each button and see if it brings us anywhere new
    while True:
        try:
            current = q.get_nowait()
        except queue.Empty:
            break

        for button in buttons:
            result = apply_button(current, button)

            if len(result) > 4:
                continue

            if result not in reachable_numbers:
                reachable_numbers.append(result)
                q.put(result)

    answer_p2 = sum(int(x) for x in reachable_numbers)
    return answer_p2

def main(filename: str):
    buttons = open(filename).read().split(' ')
    answer_p1 = solve_p1(buttons)
    print(answer_p1)
    answer_p2 = solve_p2(buttons)
    print(answer_p2)

# main('day05/example.txt')
main('day05/input.txt')