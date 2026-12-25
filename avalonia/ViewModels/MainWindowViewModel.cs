using System.Collections.Generic;
using System.Linq;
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
    private bool _isDarkMode;

    [ObservableProperty]
    private int _numPaymentsToShow = 12;

    [ObservableProperty]
    private IReadOnlyList<AmortizationEntry> _amortizationSchedule = [];

    partial void OnShowAmortizationChanged(bool value) => UpdateAmortizationView();

    public double LoanAmount => PropertyValue - DownPayment;
    public double DownPaymentPercent => DownPayment / PropertyValue * 100;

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
        {
            DownPayment = PropertyValue;
            return;
        }

        OnPropertyChanged(nameof(LoanAmount));
        OnPropertyChanged(nameof(DownPaymentPercent));

        var inputs = new MortgageInputs
        {
            PropertyValue = PropertyValue,
            DownPayment = DownPayment,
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
        AmortizationSchedule = ShowAmortization
            ? Models.MortgageCalculator.GenerateAmortizationSchedule(LoanAmount, InterestRate, LoanTermYears)
                .Take(NumPaymentsToShow).ToArray()
            : [];
    }
}
