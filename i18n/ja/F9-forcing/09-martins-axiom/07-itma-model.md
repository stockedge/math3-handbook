---
title: マーティンの公理のモデル
---

ここで、公理が true で CH が false である拡張機能を構築します。 $\kappa$ のステップを実行し、各ステップで 1 つの小さな ccc ポーズセットを取得し、それに汎用フィルターを追加します。最後に、すべての小さな CCC ポーズが順番を迎えました。難しいのは、開始時にはこれらのポーズセットのほとんどが存在しないことです。

## 全員に順番を与える

ステップ $\alpha$ では、モデル $M[G_\alpha]$ のすべてのポーズセットが表示され、そのうちの $\kappa$ が存在する可能性があります。私たちは 1 つを治療し、各ステップで新しいものが到着する間、他のもののために戻らなければなりません。したがって、タスクには 2 つの座標があります。タスクが表示されるステップ $\beta$ と、そのステップで作成するリスト内の番号 $\gamma$ です。

::: lemma lem:itma-bookkeeping (簿記)
$\kappa$ を無限基数とします。次のような関数 $\pi: \kappa \to \kappa \times \kappa$ があります。

1. $\pi(\alpha) = (\beta, \gamma)$の場合は$\beta \le \alpha$。
2. 各 $(\beta, \gamma) \in \kappa \times \kappa$ には、$\pi(\alpha) = (\beta, \gamma)$ を含む $\alpha$ があります。
:::

::: proof
@thm:crd-hessenberg により、$\kappa$ から $\kappa \times \kappa \times \kappa$ への全単射 $f$ が存在します。 $f(\alpha) = (\beta, \gamma, \delta)$にしましょう。 $\beta \le \alpha$の場合は$\pi(\alpha) = (\beta, \gamma)$にし、そうでない場合は$\pi(\alpha) = (0, 0)$にします。これによりルール 1 が得られます。指定された $\beta$ および $\gamma$ に対して、$\kappa$ 順序数 $\alpha$ があり、その $f(\alpha)$ の形式は $(\beta, \gamma, \delta)$ になります。そのうちの $\kappa$ 未満は $\beta$ 未満です。つまり、$\alpha \ge \beta$ を持つものが 1 つあり、その次に $\pi(\alpha) = (\beta, \gamma)$ があります。
:::

ルール 1 は、タスクが表示される前にタスクは処理されないことを示しています。ルール 2 は、各タスクに順番が与えられることを示しています。 $\kappa = \omega$ の場合、@fig:itma-bookkeeping は、プログラムが使用できる規則を持つこの種の関数を示します。セクション 9.9 ではこれについて説明します。

::: figure fig:itma-bookkeeping {fig=f9-itma-bookkeeping width=0.8}
$\omega \times \omega$ の簿記関数の最初の 25 ターン。セル $(\beta, \gamma)$ の数字は、タスクが処理される順番です。 $\beta$ より小さくなることはありません。
:::

## 建設

::: theorem thm:itma-solovay-tennenbaum (ソロベイとテネンバウム)
$M$ を ZFC の可算推移モデルとし、$\kappa$ を $M$ の $2^{<\kappa} = \kappa$ を持つ $M$ の非可算正則基数とします。次に、$M$ に ccc を持つポセット $\mathbb{P} \in M$ があり、$M$ 上の $\mathbb{P}$ 上の各汎用フィルター $G$ について、モデル $M[G]$ は $M$ と同じ基数を持ちます。
$$ \mathrm{MA} \quad \text{and} \quad 2^{\aleph_0} = \kappa \quad \text{are true in } M[G] . $$
:::

証明には 3 つの部分があります。カウント、名前の選択、最後のモデルが希望どおりであるかどうかのチェックです。初めて読むときは、そのカウントを当然のことと考えてください。

::: proof
*カウント。* $M$ で動作します。 $\mu < \kappa$ を無限基数とします。 $\kappa$ は正規なので、$\mu$ から $\kappa$ までの各関数は有界です。 $|\alpha|^\mu \le 2^{|\alpha| \cdot \mu} \le 2^{<\kappa}$(@eq:pcar-weak-power)も。それで
$$ \kappa^\mu \le \sum_{\alpha < \kappa} |\alpha|^\mu \le \kappa \cdot 2^{<\kappa} = \kappa . $$ {#eq:itma-count}

長さ $\kappa$ の有限サポート反復を構築し、各 $\dot{\mathbb{Q}}_\alpha$ を、最大の要素 $\check{0}$ を持つ $0 < \mu_\alpha < \kappa$ を持つ基数 $\mu_\alpha$ のチェック名とします。オーダーのみ新しい名前です。その場合、一部の $\xi < \mu_\alpha$ では、$p(\alpha)$ は常に $\check{\xi}$ になります。したがって、$\mathbb{P}_\alpha$ の条件は、$\alpha$ の有限のサブセットと、$\kappa$ より小さい有限個の順序数によって与えられます。したがって、各 $\alpha \le \kappa$ は $|\mathbb{P}_\alpha| \le \kappa$ となります。

*リスト。* $\mathbb{P}_\beta$ が定義され、ccc があるとします。すべてのペア $(\mu, \rho)$ を考えます。ここで、$\mu$ は $0 < \mu < \kappa$ の基数であり、$\rho$ は $\mu \times \mu$ のサブセットの適切な $\mathbb{P}_\beta$ 名です。 $\mathbb{P}_\beta$ の可算サブセットは最大で $\kappa^{\aleph_0} = \kappa$ です。したがって、@eq:itma-count では、各 $\mu$ に対して最大で $\kappa$ 名 $\rho$ が存在し、最大で $\kappa$ のペアが存在します。ペアを繰り返すことができるそれらのリストを修正します。
$$ (\mu_{\beta\gamma}, \rho_{\beta\gamma}) \quad \text{for } \gamma < \kappa . $$ {#eq:itma-list}

*手順* $\mathbb{P}_\alpha$ が定義されていて ccc を持っているとします。そして、$\pi(\alpha) = (\beta, \gamma)$ を @lem:itma-bookkeeping の関数 $\pi$ とします。次に $\beta \le \alpha$ なので、ステップ $\beta$ のリストが存在します。 $\mu_\alpha = \mu_{\beta\gamma}$にしましょう。 $\rho'$ を、その中の各条件 $p \in \mathbb{P}_\beta$ を $i_{\beta\alpha}(p)$ に置き換えた場合に $\rho_{\beta\gamma}$ から取得する $\mathbb{P}_\alpha$ 名とします。 @lem:itma-restriction のパート 4 により、$G_\alpha$ の $\rho'$ の値は、$G_\beta$ の $\rho_{\beta\gamma}$ の値になります。各拡張機能 $M[G_\alpha]$ では、次のことが当てはまります。

> $\mu_\alpha$ には $R$ という関係があり、$(\mu_\alpha, R, 0)$ が ccc ポーズセットであり、$(\mu_\alpha, \rho', 0)$ が ccc ポーズセットの場合は $R = \rho'$ になります。

というのは、$\rho'$ が ccc ポーズを与えない場合は、$R = \mu_\alpha \times \mu_\alpha$ を使用できます。このポーズでは、すべての要素に互換性があります。 @lem:fnam-maximum には $\dot{\le}_\alpha$ という 1 つの名前があり、$\mathbb{1}$ によって $R = \dot{\le}_\alpha$ がこのプロパティを持つように強制法されます。これで手順は完了です。 @thm:itma-ccc-iteration とは、$\alpha \le \kappa$ を含むすべての $\mathbb{P}_\alpha$ が ccc を持ちます。 $\mathbb{P} = \mathbb{P}_\kappa$にしましょう。

*最後のモデル: カージナルス。* $G$ を $M$ ではなく $\mathbb{P}$ のジェネリックにします。 @thm:cnch-ccc-cardinals によると、$M[G]$ は $M$ と同じ基数を持ちます。 $M[G]$ の各実数は、$\omega$ のサブセットの適切な名前の値です。 $M$ には、そのような名前は最大でも $(\kappa^{\aleph_0})^{\aleph_0} = \kappa$ あります。つまり、$M[G]$の$2^{\aleph_0} \le \kappa$。

*最後のモデル: 公理* $\lambda < \kappa$ を無限基数とする。 $\mathrm{MA}(\lambda)$を$M[G]$で表示します。 @lem:itma-small では、サイズ $\mu \le \lambda$ の ccc ポーズセットを見るだけで十分です。これを最大の要素として $0$ を持つセット $\mu$ に引き継ぎます。したがって、$(\mu, R, 0)$ を $M[G]$ の ccc ポセットとし、$(D_\xi)_{\xi < \lambda}$ を $M[G]$ の密集合のファミリーとします。しましょう
$$ E = \{(\xi, x) \in \lambda \times \mu : x \in D_\xi\} . $$
$M$ のペアリング関数を使用すると、$\kappa$ より小さい順序数のサブセットによって $R$ と $E$ をコーディングできます。したがって、@lem:itma-reals-last-stage によって、$R, E \in M[G_\beta]$ を含む $\beta < \kappa$ が存在します。

@prop:fnam-nice-names $R$ は、素敵な $\mathbb{P}_\beta$ 名の値です。したがって、$\mu = \mu_{\beta\gamma}$ および $R$ が $\rho_{\beta\gamma}$ の値であるような $\gamma < \kappa$ があります。 @lem:itma-bookkeeping には、$\pi(\alpha) = (\beta, \gamma)$ を含む $\alpha$、および $\alpha \ge \beta$ があります。ポセット $(\mu, R, 0)$ には、$M[G_\alpha]$ に ccc があります。 $M[G_\alpha]$ の数えられないアンチチェーンは $M[G]$ のアンチチェーンになり、両方のモデルが同じ $\omega_1$ を持つため、そこでは数えられなくなります。したがって、ステップ $\alpha$ では、$\dot{\le}_\alpha$ の値は $R$ になります。モデル $M[G_{\alpha + 1}]$ には、$M[G_\alpha]$ ではなく $(\mu, R, 0)$ で汎用的なフィルター $H_\alpha$ が含まれています。 $D_\xi$ のすべてのセットは $M[G_\beta] \subseteq M[G_\alpha]$ に含まれます。したがって、$H_\alpha$ はそれぞれに対応します。

したがって、$\mathrm{MA}(\lambda)$ は、無限の $\lambda < \kappa$ ごとに $M[G]$ で true になります。これらすべての $\lambda$ に対して @prop:itma-bounds $\lambda < 2^{\aleph_0}$、つまり $2^{\aleph_0} \ge \kappa$ となります。 $2^{\aleph_0} = \kappa$ と $\mathrm{MA}$ を合わせると true になります。
:::

各タスクに 1 ターンで十分でした。ターン後に出現する密集セットは害を及ぼしません。それらにフィルターが必要な場合は、後の $\beta$ を取得し、同じポーズセットに新しい名前と新しい番号が付けられます。

## サスリンの仮説

::: corollary cor:itma-suslin-independent (サスリン仮説の独立性)
ZFC に一貫性がある場合、$\mathrm{MA}$ および $2^{\aleph_0} = \aleph_2$ を含む ZFC も一貫しています。したがって、ZFC が一貫している場合、ZFC は Suslin の仮説を証明せず、それを反駁することもありません。
:::

::: proof
@thm:gchl-consistency により、ZFC と GCH は一致します。セクション 6.5 と同様に、GCH を使用した基本理論 ZFC には @thm:fnam-consistency を使用します。 $M$ をこの理論の十分な公理の可算推移モデルとし、$\kappa = \omega_2^M$ とします。定期的に、$M$の$2^{<\kappa} = 2^{\aleph_1} = \aleph_2 = \kappa$です。次に、@thm:itma-solovay-tennenbaum は $\mathrm{MA}$ および $2^{\aleph_0} = \aleph_2$ で拡張子を与えます。そこでは $\mathrm{MA}(\aleph_1)$ が true であるため、Suslin 行 (@thm:itma-suslin) は存在しません。したがって、ZFC は Suslin の仮説を否定しません。 @cor:gchl-suslin-in-lではそれが証明されていません。
:::

同じモデルでは、$\aleph_1$ 実数の各セットはメジャー ゼロを持ち、セクション 9.3 によるとわずかです (ただし、$\aleph_2$ 実数はあります)。これはセクション 9.1 の質問に一方向から答えます。

::: pitfall
フィルタ $H_\alpha$ は、モデル $M[G_\alpha]$ の汎用品です。 $M[G]$ 自体よりも汎用的な $M[G]$ のフィルターは、アトムのないポセットには存在しません。 MA は、$2^{\aleph_0}$ 未満の稠密セットに対してフィルターを提供しますが、すべての稠密セットに対してフィルターを提供することはありません。
:::

::: check chk:itma-model
1. 証明では、なぜ最初に $M$ のすべての小さな ccc ポーズセットの 1 つのリストを作成し、それらだけを扱うことができないのでしょうか?
2. ポセットが *最後の* モデルに ccc を持っていることをどこで使用するのでしょうか?
3. $\kappa = \omega_1^M$ について定理は何を示していますか?
4. $M$ で GCH を true とします。 $\kappa = \omega_\omega^M$を受け取ってもいいですか？ある拡張機能の $2^{\aleph_0} = \aleph_{\omega + 1}$ で $\mathrm{MA}$ は true になりますか?
:::
