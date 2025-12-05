using System.Text.RegularExpressions;

partial class Program
{
	[GeneratedRegex("mul\\((\\d{1,3}),(\\d{1,3})\\)")]
	public static partial Regex MyRegex();
	public async Task<string> SolveAsync(StreamReader inputReader)
	{
		var input = await inputReader.ReadToEndAsync();
		var matches = MyRegex().Matches(input);

        var total = 0;
        foreach (Match match in matches)
        {
            var x = int.Parse(match.Groups[1].Value);
            var y = int.Parse(match.Groups[2].Value);
            total += x * y;
	    }

        return total.ToString();
    }
}

