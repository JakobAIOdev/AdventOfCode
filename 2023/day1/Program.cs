string path = "input.txt";

string[] linesArray = File.ReadAllLines(path);

System.Console.WriteLine(Part1(linesArray));

int Part1(string[] linesArray)
{
    int total = 0;
    
    for(int i = 0; i < linesArray.Length; i++)
    {
        int firstNumber = -1;
        int lastNumber = -1;
        char[] characters = linesArray[i].ToCharArray();
        foreach(char element in characters)
        {
            int number;
            if (int.TryParse(element.ToString(), out number))
            {
                if(firstNumber == -1)
                {
                    firstNumber = number;
                }
                else lastNumber = number;
            }
        }

        if(lastNumber == -1)
        {
            lastNumber = firstNumber;
        }

        string combined = firstNumber.ToString() + lastNumber.ToString();
        total += int.Parse(combined);
    }

    return total;
}

int Part2(string[] linesArray)
{
    int total = 0;
    for(int i = 0; i < linesArray.Length; i++)
    {
        int firstNumber = -1;
        int lastNumber = -1;
        char[] characters = linesArray[i].ToCharArray();
        foreach(char element in characters)
        {
            int number;
            if (int.TryParse(element.ToString(), out number))
            {
               if(firstNumber == -1)
                {
                    firstNumber = number;
                }
                else lastNumber = number; 
            }
            else
            {

            }
        }
    }


    return total;
}

/*
one
two
three
four
five
six
seven
eight
nine
ten
*/