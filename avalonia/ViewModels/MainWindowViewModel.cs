using System;
using System.Collections.Generic;
using System.Collections.ObjectModel;
using CommunityToolkit.Mvvm.ComponentModel;
using MortgageCalculator.Models;

namespace MortgageCalculator.ViewModels;

public partial class MainWindowViewModel : ViewModelBase
{
    [ObservableProperty]
    private double _propertyValue = 300000;

    [ObservableProperty]
    private double _downPayment = 60000;

    [ObservableProperty]
    private double _interestRate = 5.5;

    [ObservableProperty]
    private uint _loanTermYears = 30;

    [ObservableProperty]
    private double _propertyTaxAnnual = 3000;

    [ObservableProperty]
    private double _homeInsuranceAnnual = 1200;

    [ObservableProperty]
    private double _pmiRate = 0.5;

    [ObservableProperty]
    private double _hoaMonthly = 0;

    [ObservableProperty]
    private MortgagePayment _payment = new();

    [ObservableProperty]
    private double _ltvRatio;

    [ObservableProperty]
    private double _totalLoanCost;

    [ObservableProperty]
    private double _totalInterest;

    [ObservableProperty]
    private bool _showAmortization;

    [ObservableProperty]
    private int _numPaymentsToShow = 12;

    public ObservableCollection<AmortizationEntry> AmortizationSchedule { get; } = new();

    public MainWindowViewModel()
    {
        UpdateCalculations();
    }

    partial void OnPropertyValueChanged(double value) => UpdateCalculations();
    partial void OnDownPaymentChanged(double value) => UpdateCalculations();
    partial void OnInterestRateChanged(double value) => UpdateCalculations();
    partial void OnLoanTermYearsChanged(uint value) => UpdateCalculations();
    partial void OnPropertyTaxAnnualChanged(double value) => UpdateCalculations();
    partial void OnHomeInsuranceAnnualChanged(double value) => UpdateCalculations();
    partial void OnPmiRateChanged(double value) => UpdateCalculations();
    partial void OnHoaMonthlyChanged(double value) => UpdateCalculations();
    partial void OnNumPaymentsToShowChanged(int value) => UpdateAmortizationView();

    private void UpdateCalculations()
    {
        if (DownPayment > PropertyValue)
            DownPayment = PropertyValue;

        var inputs = new MortgageInputs
        {
            PropertyValue = PropertyValue,
            DownPayment = DownPayment,
            LoanAmount = PropertyValue - DownPayment,
            InterestRate = InterestRate,
            LoanTermYears = LoanTermYears,
            PropertyTaxAnnual = PropertyTaxAnnual,
            HomeInsuranceAnnual = HomeInsuranceAnnual,
            PmiRate = PmiRate,
            HoaMonthly = HoaMonthly
        };

        Payment = Models.MortgageCalculator.CalculatePayment(inputs);
        LtvRatio = Models.MortgageCalculator.CalculateLtv(inputs.PropertyValue, inputs.LoanAmount);
        TotalLoanCost = Models.MortgageCalculator.CalculateTotalCost(Payment.PrincipalInterest, LoanTermYears);
        TotalInterest = TotalLoanCost - inputs.LoanAmount;

        UpdateAmortizationView();
    }

    private void UpdateAmortizationView()
    {
        var fullSchedule = Models.MortgageCalculator.GenerateAmortizationSchedule(
            PropertyValue - DownPayment,
            InterestRate,
            LoanTermYears
        );

        AmortizationSchedule.Clear();
        int count = Math.Min(NumPaymentsToShow, fullSchedule.Count);
        for (int i = 0; i < count; i++)
        {
            AmortizationSchedule.Add(fullSchedule[i]);
        }
    }
}
