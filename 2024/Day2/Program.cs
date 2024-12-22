string path = "input.txt";
string[] lines = File.ReadAllLines(path);

System.Console.WriteLine($"Safe Reports: {Part1(lines)}");


int Part1(string[] lines)
{
    int isSafe = 0;
    for(int i=0; i < lines.Length; i++)
    {
        string line = lines[i];
        string[] entries = line.Split(' ');
        //System.Console.WriteLine($"Line: {i}");

        int[] difference = new int[entries.Length-1];
        int differencePair;
        for(int j=0; j < entries.Length-1; j++)
        {

            differencePair = Convert.ToInt32(entries[j]) - Convert.ToInt32(entries[j+1]);
            difference[j] += differencePair;
        }

        if(CheckSafe2(difference))
        {
            isSafe += 1;
            
        }


    }
    return isSafe;
}



bool CheckSafe2(int[] difference)
{
    int errorCountRange = 0;
    int errorPositionRange;
    for(int i = 0; i < difference.Length; i++)
    {
        if(!(difference[i] > 0 && difference[i] < 4 || difference[i] < 0 && difference[i] > -4))
        {
            errorCountRange += 1;
            errorPositionRange = i;
        }
    }

    if(errorCountRange < 1)
    {
        bool allPositive = difference.All(x => x > 0);
        bool allNegative = difference.All(x => x < 0);
        if(allNegative || allPositive) return true;


    }

    return false;
}

System.Console.WriteLine(Part1(lines));