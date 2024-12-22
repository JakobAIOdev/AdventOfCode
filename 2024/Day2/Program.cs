using System.Runtime.CompilerServices;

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

        if(DifferenceInRange(difference))
        {
            if(IsConstant(difference)) // 538
            {
                isSafe += 1;
            }
            
        }


    }
    return isSafe;
}

bool DifferenceInRange(int[] difference)
{
    int count = 0;
    for(int i = 0; i < difference.Length; i++)
    {
        if(difference[i] > 0 && difference[i] < 4)
        {
            count += 1;
        }
        else if(difference[i] < 0 && difference[i] > -4)
        {
            count += 1;
        }
    }

    if(count == difference.Length)
    {
        return true;
    } else return false;
}

bool IsConstant(int[] difference)
{
    int count = 0;
    if(difference[0] > 0)
    {
        for(int i = 0; i < difference.Length; i++)
        {
            if(difference[i] > 0)
            {
                count +=1;
            }
        }
    }
    else if (difference[0] < 0)
    {
        for(int i = 0; i < difference.Length; i++)
        {
            if(difference[i] < 0)
            {
                count +=1;
            }
        }
    }

    if(count == difference.Length)
    {
        return true;
    } else return false;
}

