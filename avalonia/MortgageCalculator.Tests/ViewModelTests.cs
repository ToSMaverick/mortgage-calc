using MortgageCalculator.ViewModels;

namespace MortgageCalculator.Tests;

public class ViewModelTests
{
    [Fact]
    public void ShrinkingPropertyValueClampsDownPaymentAndRefreshesSummary()
    {
        var vm = new MainWindowViewModel { PropertyValue = 50000 };
        Assert.Equal(50000, vm.DownPayment);
        Assert.Equal(100, vm.DownPaymentPercent);
        Assert.Equal(0, vm.LoanAmount);
        Assert.Equal(350, vm.Payment.TotalMonthly);

        vm.DownPayment = 0;
        Assert.Equal(50000, vm.LoanAmount);
        Assert.Equal(100, vm.LtvRatio);
        Assert.Equal(20.83, vm.Payment.Pmi, 2);
    }

    [Fact]
    public void ExpandedScheduleTracksPaymentCountAndLoanTerm()
    {
        var vm = new MainWindowViewModel();
        Assert.Empty(vm.AmortizationSchedule);
        vm.ShowAmortization = true;
        Assert.Equal(12, vm.AmortizationSchedule.Count);
        vm.NumPaymentsToShow = 480;
        Assert.Equal(360, vm.AmortizationSchedule.Count);
        vm.LoanTermYears = 40;
        Assert.Equal(480, vm.AmortizationSchedule.Count);
        vm.InterestRate = 0;
        Assert.Equal(500, vm.AmortizationSchedule[0].PrincipalPayment);
        Assert.Equal(240000, vm.TotalLoanCost);
        Assert.Equal(0, vm.TotalInterest);
        vm.NumPaymentsToShow = 1;
        Assert.Single(vm.AmortizationSchedule);
    }

    [Fact]
    public void DarkModeChangesNotifyTheSwitchWithoutChangingTheLoan()
    {
        var vm = new MainWindowViewModel { IsDarkMode = true };
        Assert.PropertyChanged(vm, nameof(vm.IsDarkMode), () => vm.IsDarkMode = false);
        Assert.False(vm.IsDarkMode);
        Assert.Equal(1712.69, vm.Payment.TotalMonthly, 2);
    }
}
