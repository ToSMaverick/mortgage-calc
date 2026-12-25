using MortgageCalculator.Models;
using Calculator = MortgageCalculator.Models.MortgageCalculator;

namespace MortgageCalculator.Tests;

public class CalculatorTests
{
    [Fact]
    public void ExtremeFiniteRateDoesNotOverflowTheAnnuityFactor()
    {
        Assert.Equal(2400000, Calculator.CalculatePrincipalAndInterest(240000, 12000, 40), 2);
    }

    [Theory]
    [InlineData(0, 500)]
    [InlineData(1e-16, 500)]
    [InlineData(12000, 2400000)]
    public void SchedulePaysOffWithoutSignedDust(double rate, double payment)
    {
        var schedule = Calculator.GenerateAmortizationSchedule(240000, rate, 40);
        Assert.Equal(480, schedule.Count);
        Assert.Equal(payment, schedule[0].PaymentAmount, 2);
        Assert.Equal(240000, schedule.Sum(row => row.PrincipalPayment), 2);
        Assert.Equal(0, schedule[^1].RemainingBalance);
        Assert.False(double.IsNegative(schedule[^1].RemainingBalance));
    }

    [Fact]
    public void ZeroInterestWithFractionalPaymentsEndsAtPositiveZero()
    {
        var schedule = Calculator.GenerateAmortizationSchedule(240000, 0, 30);
        Assert.Equal(666.67, schedule[0].PrincipalPayment, 2);
        Assert.Equal(0, schedule[0].InterestPayment);
        Assert.Equal(0, schedule[^1].RemainingBalance);
        Assert.False(double.IsNegative(schedule[^1].RemainingBalance));
        Assert.Equal("$0.00", Usd.Format(schedule[^1].RemainingBalance));
    }

    [Theory]
    [InlineData(-0.0, "$0.00")]
    [InlineData(-2.91e-11, "$0.00")]
    [InlineData(-0.00499, "$0.00")]
    [InlineData(0.005, "$0.01")]
    [InlineData(1712.69, "$1,712.69")]
    public void FormatsUsdWithoutNegativeZero(double value, string expected)
    {
        Assert.Equal(expected, Usd.Format(value));
    }

    [Theory]
    [InlineData(60000, 0)]
    [InlineData(61000, 0)]
    [InlineData(30000, 112.50)]
    public void PmiAppliesOnlyAboveEightyPercentLtv(double downPayment, double pmi)
    {
        var payment = Calculator.CalculatePayment(new MortgageInputs { DownPayment = downPayment });
        Assert.Equal(pmi, payment.Pmi, 2);
    }

    [Fact]
    public void DefaultLoanIncludesMonthlyTaxAndInsurance()
    {
        var payment = Calculator.CalculatePayment(new MortgageInputs());
        Assert.Equal(1362.69, payment.PrincipalInterest, 2);
        Assert.Equal(250, payment.PropertyTax);
        Assert.Equal(100, payment.HomeInsurance);
        Assert.Equal(1712.69, payment.TotalMonthly, 2);
    }
}
