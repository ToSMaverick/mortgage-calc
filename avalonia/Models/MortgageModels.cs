using System;
using System.Collections.Generic;

namespace MortgageCalculator.Models;

public class MortgageInputs
{
    public double PropertyValue { get; set; } = 300000.0;
    public double DownPayment { get; set; } = 60000.0;
    public double LoanAmount { get; set; } = 240000.0;
    public double InterestRate { get; set; } = 5.5;
    public uint LoanTermYears { get; set; } = 30;
    public double PropertyTaxAnnual { get; set; } = 3000.0;
    public double HomeInsuranceAnnual { get; set; } = 1200.0;
    public double PmiRate { get; set; } = 0.5;
    public double HoaMonthly { get; set; } = 0.0;
}

public class MortgagePayment
{
    public double PrincipalInterest { get; set; }
    public double PropertyTax { get; set; }
    public double HomeInsurance { get; set; }
    public double Pmi { get; set; }
    public double Hoa { get; set; }
    public double TotalMonthly { get; set; }
}

public class AmortizationEntry
{
    public uint PaymentNumber { get; set; }
    public double PaymentAmount { get; set; }
    public double PrincipalPayment { get; set; }
    public double InterestPayment { get; set; }
    public double RemainingBalance { get; set; }
}
