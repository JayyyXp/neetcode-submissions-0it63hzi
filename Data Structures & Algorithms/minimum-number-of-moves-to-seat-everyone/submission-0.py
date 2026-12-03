class Solution:
    def minMovesToSeat(self, seats: List[int], students: List[int]) -> int:
        seats.sort()
        students.sort()

        print(seats)
        print(students)
        ans = 0
        for seat, student in zip(seats, students):
            ans += abs(student - seat)
        return ans