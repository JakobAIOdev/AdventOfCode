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

        if(CheckSafe(difference))
        {
            System.Console.WriteLine("IsSafe -Step1: " + PrintLine(difference));
            isSafe ++; 
        }
        else if(Check2(difference))
        {
            System.Console.WriteLine("IsSafe -Step2: " + PrintLine(difference));
            isSafe ++;
        }
        

    }
    return isSafe;
}



bool Check2(int[] difference)
{
    int errorCount = 0;
    int errorPosition = -1;
    for(int i = 0; i < difference.Length; i++)
    {
        if(!((difference[i] > 0 && difference[i] < 4) || (difference[i] < 0 && difference[i] > -4)))
        {
            errorCount += 1;
            errorPosition = i;
        }
    }

    if(errorCount >= 2) return false;
    else if(errorPosition != -1)
    {
        //System.Console.WriteLine(PrintLine(difference) + "error at: " +  errorPosition);
        List<int> newList = difference.ToList();
        newList.RemoveAt(errorPosition);
        bool allPositive = newList.All(x => x > 0);
        bool allNegative = newList.All(x => x < 0);
        if(allNegative || allPositive)
        {
            //System.Console.WriteLine("success after check: " + PrintList(newList));
            return true;
        }
    }

    

    return false;

} 


bool CheckSafe(int[] difference)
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

string PrintLine(int[] difference)
{
    string output = "";
    foreach(int element in difference)
    {
        output += element + ", ";
    }
    return output;
}

string PrintList(List<int> list)
{
    string output = "";
    foreach(int element in list)
    {
        output += element + ", ";
    }
    return output;
}