using Avalonia.Controls;
using Avalonia.Controls.Primitives;
using Avalonia.Data.Converters;
using Avalonia.Interactivity;
using Avalonia.Styling;
using Avalonia.Threading;
using MortgageCalculator.Models;
using MortgageCalculator.ViewModels;

namespace MortgageCalculator.Views;

public partial class MainWindow : Window
{
    public static readonly FuncValueConverter<double, string> Currency = new(Usd.Format);
    public static readonly FuncValueConverter<double, GridLength> Share = new(value =>
        value == 0 ? new GridLength(0) : new GridLength(value, GridUnitType.Star));
    public static readonly FuncValueConverter<uint, string> Term = new(years => years == 1 ? "1 year" : $"{years} years");
    public static readonly FuncValueConverter<bool, string> ScheduleLabel = new(open =>
        open ? "Hide Amortization Schedule" : "Show Amortization Schedule");

    public MainWindow()
    {
        InitializeComponent();
        ActualThemeVariantChanged += (_, _) => SyncTheme();
        DataContextChanged += (_, _) => SyncTheme();
        SizeChanged += (_, e) => Classes.Set("compact", e.NewSize.Width <= 950);
    }

    private void SyncTheme()
    {
        if (DataContext is MainWindowViewModel vm)
            vm.IsDarkMode = ActualThemeVariant == ThemeVariant.Dark;
    }

    private void ChangeTheme(object? sender, RoutedEventArgs e)
    {
        RequestedThemeVariant = sender is ToggleButton { IsChecked: true } ? ThemeVariant.Dark : ThemeVariant.Light;
    }

    private void RevealSchedule(object? sender, RoutedEventArgs e)
    {
        if (sender is ToggleButton { IsChecked: true })
            Dispatcher.UIThread.Post(() => Schedule.BringIntoView(), DispatcherPriority.Loaded);
    }
}
