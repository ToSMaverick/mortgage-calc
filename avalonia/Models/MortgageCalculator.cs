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

        // Sum discounted unit payments. This also works at zero and tiny rates
        // without cancellation, and never raises a large rate to a positive power.
        double presentValue = 0;
        for (uint i = 0; i < n; i++)
            presentValue = (presentValue + 1) / (1 + r);

        return loanAmount / presentValue;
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
            // Discount the final principal portion instead of subtracting nearly
            // equal payment and interest amounts at high rates.
            double principalPayment = monthlyPayment * Math.Pow(1 + monthlyRate, -(double)(totalPayments - i + 1));
            remainingBalance -= principalPayment;

            schedule.Add(new AmortizationEntry
            {
                PaymentNumber = i,
                PaymentAmount = monthlyPayment,
                PrincipalPayment = principalPayment,
                InterestPayment = interestPayment,
                RemainingBalance = i == totalPayments || remainingBalance < 0.005 ? 0.0 : remainingBalance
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
