function Rewards({ onBack }) {
  const offers = [
    {
      icon: "🎁",
      title: "Welcome Reward",
      description: "Enjoy your first simulated reward.",
      reward: "₹50 cashback",
      tag: "Welcome offer",
    },
    {
      icon: "🛍️",
      title: "Shopping Discount",
      description: "Explore discounts on shopping.",
      reward: "10% OFF",
      tag: "Shopping",
    },
    {
      icon: "🍔",
      title: "Food Offer",
      description: "Save on your next food order.",
      reward: "₹30 OFF",
      tag: "Food",
    },
  ];

  return (
    <div className="min-h-screen bg-[#F7F8F3] text-[#142B3B]">
      {/* Header */}
      <header className="bg-[#142B3B] text-white px-6 py-5">
        <div className="max-w-5xl mx-auto flex items-center gap-4">
          <button onClick={onBack} className="text-2xl hover:text-[#20BFA9]">
            ←
          </button>
          <h1 className="text-xl font-bold">Just Pay Rewards</h1>
        </div>
      </header>

      <main className="max-w-5xl mx-auto px-5 py-8">
        {/* Rewards Summary */}
        <section className="bg-[#142B3B] text-white rounded-3xl p-8">
          <p className="text-gray-300">Your Reward Points</p>

          <h2 className="text-4xl font-bold mt-3">
            250 <span className="text-[#20BFA9]">Points</span>
          </h2>

          <p className="text-gray-300 text-sm mt-3">
            Collect points through simulated Just Pay activities.
          </p>
        </section>

        {/* Cashback */}
        <section className="mt-8">
          <h2 className="text-xl font-bold mb-4">Cashback and Offers</h2>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
            {offers.map((offer) => (
              <div
                key={offer.title}
                className="bg-white rounded-2xl p-6 shadow-sm hover:shadow-md"
              >
                <div className="text-4xl mb-4">{offer.icon}</div>

                <span className="text-xs bg-[#D6E86A] px-3 py-1 rounded-full font-semibold">
                  {offer.tag}
                </span>

                <h3 className="font-bold text-lg mt-4">{offer.title}</h3>

                <p className="text-sm text-gray-500 mt-2">
                  {offer.description}
                </p>

                <p className="text-[#168F7F] font-bold text-xl mt-5">
                  {offer.reward}
                </p>

                <button
                  disabled
                  className="w-full mt-5 bg-gray-200 text-gray-500 py-3 rounded-xl font-semibold cursor-not-allowed"
                >
                  Coming Soon
                </button>
              </div>
            ))}
          </div>
        </section>

        <p className="text-center text-xs text-gray-400 mt-10">
          Rewards are for demonstration only. No real cashback or discounts are
          issued.
        </p>
      </main>
    </div>
  );
}

export default Rewards;
