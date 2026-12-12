function Settings({ onBack, onLogout }) {
  const settingsGroups = [
    {
      title: "Account and Security",
      items: [
        { icon: "👤", label: "Account information" },
        { icon: "🔒", label: "Security settings" },
        { icon: "🛡️", label: "Privacy settings" },
        { icon: "🔔", label: "Notification preferences" },
      ],
    },
    {
      title: "Legal",
      items: [
        { icon: "📄", label: "Terms and conditions" },
        { icon: "🔐", label: "Privacy policy" },
        { icon: "📋", label: "About Just Pay" },
      ],
    },
    {
      title: "Support",
      items: [
        { icon: "❓", label: "Help and support" },
        { icon: "💬", label: "Contact us" },
      ],
    },
  ];

  return (
    <div className="min-h-screen bg-[#F7F8F3] text-[#142B3B]">
      <header className="bg-[#142B3B] text-white px-6 py-5">
        <div className="max-w-3xl mx-auto flex items-center gap-4">
          <button
            onClick={onBack}
            className="text-2xl hover:text-[#20BFA9]"
            aria-label="Go back"
          >
            ←
          </button>

          <h1 className="text-2xl font-bold">Settings</h1>
        </div>
      </header>

      <main className="max-w-3xl mx-auto px-5 py-8">
        <div className="bg-white rounded-2xl p-5 shadow-sm mb-7">
          <h2 className="font-bold text-lg">Just Pay</h2>
          <p className="text-gray-500 text-sm mt-1">
            Manage your account, security and preferences.
          </p>
        </div>

        {settingsGroups.map((group) => (
          <section key={group.title} className="mb-7">
            <h2 className="font-bold text-lg mb-3">{group.title}</h2>

            <div className="bg-white rounded-2xl shadow-sm divide-y divide-gray-100">
              {group.items.map((item) => (
                <button
                  type="button"
                  key={item.label}
                  onClick={() =>
                    alert(`${item.label} will be available in a future update.`)
                  }
                  className="w-full flex items-center justify-between p-4 text-left hover:bg-gray-50"
                >
                  <span className="flex items-center gap-3">
                    <span className="text-xl">{item.icon}</span>
                    <span className="font-medium">{item.label}</span>
                  </span>
                  <span className="text-gray-400">›</span>
                </button>
              ))}
            </div>
          </section>
        ))}

        <button
          type="button"
          onClick={onLogout}
          className="w-full bg-red-50 text-red-600 font-bold p-4 rounded-xl hover:bg-red-100 transition"
        >
          Log out
        </button>

        <p className="text-center text-xs text-gray-400 mt-6">
          Just Pay · Simulated payment application
        </p>
      </main>
    </div>
  );
}

export default Settings;
