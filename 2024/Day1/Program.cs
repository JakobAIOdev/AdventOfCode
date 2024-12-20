
List<string> lines = new(File.ReadAllLines("Input.txt"));

List<int> leftList = new();
List<int> rightList = new();
foreach (string line in lines)
{
    string[] splitedLine = line.Split("   ");
    leftList.Add(Convert.ToInt32(splitedLine[0]));
    rightList.Add(Convert.ToInt32(splitedLine[1]));
}


int Part1()
{
    int totalDifference = 0;
    int lastLowestNumberLeft = 0;
    int lastLowestNumberRight = 0;
    bool check = false;
    for(int i = 0; i < lines.Count; i++)
    {
        int lowestNumberLeft = leftList.Min();
        int lowestNumberRight = rightList.Min();
        while(check == false)
            if(lastLowestNumberLeft == lowestNumberLeft)
            {
                leftList.Remove(lowestNumberLeft);
                lowestNumberLeft = leftList.Min();
                continue;
            }
            else if(lastLowestNumberRight == lowestNumberRight)
            {
                rightList.Remove(lowestNumberRight);
                lowestNumberRight = rightList.Min();
                continue;
            }
            else
            {
                check = true;
            }

        lastLowestNumberLeft = lowestNumberLeft;
        lastLowestNumberRight = lowestNumberRight;

        leftList.Remove(lowestNumberLeft);
        rightList.Remove(lowestNumberRight);

        int difference = lowestNumberLeft - lowestNumberRight;
        if(difference < 0)
        {
            difference *= -1;
        }

        totalDifference += difference;
    }

    Console.WriteLine($"Answer Part1 is: {totalDifference}");
    return totalDifference;

}

Part1();


int Part2()
{
    List<string> lines = new(File.ReadAllLines("Input.txt"));

    List<int> leftList = new();
    List<int> rightList = new();
    foreach (string line in lines)
    {
        string[] splitedLine = line.Split("   ");
        leftList.Add(Convert.ToInt32(splitedLine[0]));
        rightList.Add(Convert.ToInt32(splitedLine[1]));
    }

    int total = 0;
    for(int i = 0; i < lines.Count; i++)
    {
        int val = leftList[i];
        int count = 0;
        for(int j = 0; j < lines.Count; j++)
        {
            if(val == rightList[j]) count +=1;
        }
        total += val * count;
    }
    Console.WriteLine($"Answer Part2 is: {total}");
    return total;
}

Part2();
