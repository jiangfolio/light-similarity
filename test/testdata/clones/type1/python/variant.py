def sum_logic(n):  # comments / spacing
    s = 0
    for i in range(1, n + 1):
        if i % 2 == 0:
            s = s + i
        else:
            s = s + i * 2
    return s
