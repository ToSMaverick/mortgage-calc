using System;
using System.Globalization;

namespace MortgageCalculator.Models;

public static class Usd
{
    public static string Format(double value) =>
        (Math.Abs(value) < 0.005 ? 0.0 : value).ToString("C2", CultureInfo.GetCultureInfo("en-US"));
}
