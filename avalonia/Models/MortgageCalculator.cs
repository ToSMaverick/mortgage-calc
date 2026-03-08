using System;
using System.Collections.Generic;

namespace MortgageCalculator.Models;

public static class MortgageCalculator
{
    public static MortgagePayment CalculatePayment(MortgageInputs inputs)
    {
        double principalInterest = CalculatePrincipalAndInterest(
            inputs.LoanAmount,
            inputs.InterestRate,
            inputs.LoanTermYears
        );

        // Mimic the Rust side's libc::getpid() call
        int pid = Environment.ProcessId;
        Console.WriteLine($"Hello-CSharp pid: {pid}");

        double propertyTax = inputs.PropertyTaxAnnual / 12.0;
        double homeInsurance = inputs.HomeInsuranceAnnual / 12.0;

        // Calculate PMI if down payment is less than 20% of property value
        double ltvRatio = inputs.LoanAmount / inputs.PropertyValue;
        double pmi = ltvRatio > 0.8 ? (inputs.LoanAmount * inputs.PmiRate / 100.0) / 12.0 : 0.0;

        double totalMonthly = principalInterest + propertyTax + homeInsurance + pmi + inputs.HoaMonthly;

        return new MortgagePayment
        {
            PrincipalInterest = principalInterest,
            PropertyTax = propertyTax,
            HomeInsurance = homeInsurance,
            Pmi = pmi,
            Hoa = inputs.HoaMonthly,
            TotalMonthly = totalMonthly
        };
    }

    public static double CalculatePrincipalAndInterest(double loanAmount, double interestRate, uint termYears)
    {
        uint n = termYears * 12;
        double r = interestRate / 100.0 / 12.0;

        if (r == 0.0)
        {
            return loanAmount / n;
        }

        double numerator = r * Math.Pow(1.0 + r, n);
        double denominator = Math.Pow(1.0 + r, n) - 1.0;

        return loanAmount * (numerator / denominator);
    }

    public static List<AmortizationEntry> GenerateAmortizationSchedule(double loanAmount, double interestRate, uint termYears)
    {
        uint totalPayments = termYears * 12;
        var schedule = new List<AmortizationEntry>((int)totalPayments);
        double monthlyRate = interestRate / 100.0 / 12.0;
        double monthlyPayment = CalculatePrincipalAndInterest(loanAmount, interestRate, termYears);

        double remainingBalance = loanAmount;

        for (uint i = 1; i <= totalPayments; i++)
        {
            double interestPayment = remainingBalance * monthlyRate;
            double principalPayment = monthlyPayment - interestPayment;
            remainingBalance -= principalPayment;

            schedule.Add(new AmortizationEntry
            {
                PaymentNumber = i,
                PaymentAmount = monthlyPayment,
                PrincipalPayment = principalPayment,
                InterestPayment = interestPayment,
                RemainingBalance = remainingBalance < 0.01 ? 0.0 : remainingBalance
            });
        }

        return schedule;
    }

    public static double CalculateLtv(double propertyValue, double loanAmount)
    {
        return (loanAmount / propertyValue) * 100.0;
    }

    public static double CalculateTotalCost(double monthlyPayment, uint termYears)
    {
        return monthlyPayment * (termYears * 12);
    }
}
