N = int(input("введите размерность массива: "))
A = [int(x) for x in input("введите массив: ").split()]
for i in range(0, N):
    print(A[i])
    if i % 2 == 0:
        A[i] = abs(A[i])
print(A)
