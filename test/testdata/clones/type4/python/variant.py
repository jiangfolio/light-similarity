def sum_logic(n):
    s = 0
    i = 1
    while i <= n:
        s += i if i % 2 == 0 else i * 2
        i += 1
    return s
