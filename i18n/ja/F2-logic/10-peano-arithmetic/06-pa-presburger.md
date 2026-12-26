---
title: プレスバーガー算術
---

乗算を省略すると、状況が変わります。加法を伴う自然数の理論には、各文を決定する単純な公理セットがあります。第 9 章では、量化子の削除とその定義可能なセット (@prop:dfn-presburger-periodic) について説明しました。このセクションでは公理を示し、その結果を導き出します。

::: definition def:pa-presburger (プレスバーガー算術)
$\mathcal{L}_+ = \{0, S, +, <\}$ にしましょう。 **プレスバーガー算術** $\mathsf{Pr}$ は、@def:pa-robinson の公理 Q1 ～ Q5 および Q8、および $\mathcal{L}_+$ のすべての式 $\varphi$ に対する帰納公理 $\mathrm{I}_\varphi$ で構成される $\mathcal{L}_+$ 文のセットです。
:::

構造 $\mathfrak{N}_+ = (\mathbb{N}, 0, S, +, <)$ は $\mathsf{Pr}$ のモデルです。 @prop:pa-add-commutative のパート 1 ～ 3 と @prop:pa-order のパート 1 ～ 4 の証明では、これらの公理のみが使用されます。したがって、$\mathsf{Pr}$ はこれらの法則を証明し、それらを各標準番号 $\bar{m}$ で除算し、@prop:pa-division の証明によって、$y \cdot q$ を $q$ のコピーの $m$ の合計で置き換えます。

::: theorem thm:pa-presburger-complete (プレスバーガーの定理)
$\mathsf{Pr}$は完了したので、$\operatorname{Cn}(\mathsf{Pr}) = \operatorname{Th}(\mathfrak{N}_+)$。 $\mathcal{L}_+$の$\sigma$の文ごとに、$\mathfrak{N}_+ \models \sigma$かどうかを判定するプログラムがあります。
:::

この定理は M. Presburger に遡り、彼は量化子 [@presburger1929] の消去によって証明しました。方法は@sec:dfn-quantifier-eliminationのものです。 $m \geq 2$ に対する合同式 $x \equiv_m y$ を追加します。それぞれは、$\mathsf{Pr}$ で $\exists z \, (x = y + m z \vee y = x + m z)$ によって定義されます。ここで、$m z$ は、$m$ 項 $z$ の合計です。したがって、$\mathsf{Pr}$ では、各式は量化子のない式と同等になります。数量詞のない文は、$\mathsf{Pr}$ のように数値を比較して判定します。エリミネーションはプログラムなので、決定方法を与えます。完全性も 1 つあります。$\mathsf{Pr}$ の公理をリストできるため、@rem:dfn-complete-decidable が適用されます。

たとえば、$\forall x \, \exists y \, (x = y + y \vee x = S(y + y))$ という文は、$\mathfrak{N}_+$ では true になります。したがって、$\mathsf{Pr}$ はそれを証明しており、$\mathsf{Pr}$ の各モデルはそれを満たしています。 $\mathsf{Pr}$ の各非標準モデルでは、各要素は偶数または奇数です。

@thm:pa-order-type の証明には、$\bar{2}$ による加算、順序、除算の法則のみが使用されました。したがって、これは $\mathsf{Pr}$ にも当てはまります。$\mathsf{Pr}$ の可算非標準モデルには、次数タイプ $\mathbb{N} + \mathbb{Q} \times \mathbb{Z}$ もあります。

## 乗算は定義できません

$\mathfrak{N}_+$ 内の $\mathbb{N}$ の定義可能なサブセットは、ある時点から周期的なセット (@prop:dfn-presburger-periodic) です。 @fig:pa-presburger-sets はその一部を示しています。これは強力な制限であり、乗算は除外されます。

::: figure fig:pa-presburger-sets {fig=f2-pa-presburger-sets width=0.95}
$\{0, 1, \dots, 29\}$ のサブセット (行ごとに 1 つ)。メンバーは塗りつぶされた正方形として描画されます。最初の 3 行は偶数、$5$ で割ったときに余り $1$ または $2$ が残る数値、および $20$ 以降のすべての数値を合わせた有限集合です。それぞれはある時点から周期的になるため、$\mathfrak{N}_+$ で定義できます。正方形はそうではありません。それらの間のギャップは拡大します。
:::

::: proposition prop:pa-mul-not-definable (乗算は加算からは定義できません)
$\mathcal{L}_+$ の式 $\varphi(x, y, z)$ は、$\mathfrak{N}_+$ のセット $\{ (x, y, z) \in \mathbb{N}^3 : x \cdot y = z \}$ を定義しません。
:::

::: proof
$\varphi$ がそうだと仮定します。次に、$\exists x \, \varphi(x, x, z)$ は正方形の集合 $\{0, 1, 4, 9, \dots\}$ を定義します。 $N$から周期$p$で周期的であるとします。 $n \geq \max(N, p)$ を取得してください。次に、$n^2 \geq N$ と $n^2$ は正方形なので、$n^2 + p$ は正方形になります。しかし、$n^2 < n^2 + p < n^2 + 2n + 1 = (n + 1)^2$ なので、そうではありません。これは @prop:dfn-presburger-periodic と矛盾します。
:::

::: lean prop:pa-mul-not-definable
:::

したがって、$\mathfrak{N}_+$ は $\mathfrak{N}$ よりも弱い構造になります。乗算が追加されると、定義可能なセットには、素数、$2$ のべき乗、および第 11 章に示すように、プログラムでリストできる各セットが含まれます。価格は完成度です。 $\operatorname{Th}(\mathfrak{N})$ は決定不可能であり、プログラムがリストできる一連の公理によって $\mathcal{L}_A$ の各文を決定することはできません。第 11 章ではこれらの定理について説明します。

::: check chk:pa-presburger
1. セット $\{ x : x \equiv_3 1 \}$ は $\mathfrak{N}_+$ で定義できますか? $\mathcal{L}_+$の式を与えてください。
2. 素数のセットは $\mathfrak{N}_+$ で定義できますか? @prop:dfn-presburger-periodicを使用してください。
3. @prop:pa-mul-not-definable の証明に $n \geq p$ が必要なのはなぜですか?
:::
