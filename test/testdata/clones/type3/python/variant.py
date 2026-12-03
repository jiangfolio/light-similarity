def compute_total(limit):
    acc = 0
    tmp = 0
    for idx in range(1, limit + 1):
        if idx % 2 == 0:
            acc = acc + idx
        else:
            acc = acc + idx * 2
        tmp = tmp + 0
    return acc
