---
title: コンピューティング
---

プログラムにプラン $E$ と 2 つのインデックス $\alpha$ および $\beta$ を与えます。 @thm:east-eastonの型番$M[G]$内の$\aleph_\alpha^{\aleph_\beta}$のインデックスで回答します。計画が法律に違反する場合、プログラムはそれを拒否し、その欠陥を指摘します。このためには、$2^\lambda$ だけでなく、すべての累乗 $\kappa^\lambda$ のルールが必要です。 SCH はそのようなルールを提供し、$2^\lambda$ の値のみが必要です。

::: proposition prop:east-powers (SCH に基づくすべての権限)
SCH を true とし、$\kappa$ と $\lambda$ を無限基数とします。

1. $\kappa \le 2^\lambda$の場合は$\kappa^\lambda = 2^\lambda$。
2. $2^\lambda < \kappa$ と $\lambda < \operatorname{cf}(\kappa)$ の場合は、$\kappa^\lambda = \kappa$。
3. $2^\lambda < \kappa$ と $\operatorname{cf}(\kappa) \le \lambda$ の場合は、$\kappa^\lambda = \kappa^+$。
4. $\kappa$ を単数形とし、$\rho = 2^{<\kappa}$ とします。一部の $\mu < \kappa$ が $2^\mu = \rho$ の場合は、$2^\kappa = \rho$。そうでない場合は、$2^\kappa = \rho^+$。
:::

::: proof
*パート 1.* $2^\lambda \le \kappa^\lambda \le (2^\lambda)^\lambda = 2^\lambda$。

*パート 2 と 3。* $\lambda$ を修正し、$\kappa > 2^\lambda$ で誘導を使用します。まずは$\kappa = \nu^+$にしてみます。次に、$\nu \ge 2^\lambda$、パート 1 または誘導によって $\nu^\lambda \le \nu^+ = \kappa$。ハウスドルフの公式 (@thm:cof-hausdorff) は $\kappa^\lambda = \kappa \cdot \nu^\lambda = \kappa$ を与えます。 $\kappa$はレギュラー、$\lambda < \kappa$なのでパート2です。

ここで、$\kappa$ を限界基数とします。各基数 $\nu < \kappa$ に対して、パート 1 または帰納法により、$\nu^\lambda < \kappa$ が得られます。 $\lambda < \operatorname{cf}(\kappa)$ の場合、$\lambda$ から $\kappa$ までの各関数は制限されます。したがって、$\kappa^\lambda$ は最大ですべての $\alpha < \kappa$ に対する $|\alpha|^\lambda$ の合計であり、これは最大でも $\kappa \cdot \kappa = \kappa$ になります。

$\theta = \operatorname{cf}(\kappa) \le \lambda$ にしましょう。したがって、$\kappa$ は単数になります。 $\kappa$ を $i < \theta$ の無限基数 $\kappa_i < \kappa$ の最高値とします。ケーニッヒの定理 (@thm:cof-konig) により、$\kappa = \sum_{i < \theta} \kappa_i < \prod_{i < \theta} \kappa_i^+$ が得られます。枢機卿 $\nu_i = \kappa_i^+$ は $\kappa$ より下にあり、勢力 $\nu_i^\lambda$ も同様です。それで
$$ \kappa^\lambda \le \Bigl( \prod_{i < \theta} \nu_i \Bigr)^\lambda = \prod_{i < \theta} \nu_i^\lambda \le \kappa^\theta \le \kappa^\lambda . $$
したがって、$\kappa^\lambda = \kappa^\theta$。 $2^\theta \le 2^\lambda < \kappa$ があり、SCH は $\kappa^\theta = \kappa^+$ を与えます。

*パート 4.* $\theta = \operatorname{cf}(\kappa)$ にしましょう。 @eq:east-singular-power によって、$2^\kappa = \rho^\theta$ になります。最初のケースでは、$\mu < \kappa$ を $\mu \ge \theta$ および $2^\mu = \rho$ と組み合わせます。続いて$\rho^\theta = 2^{\mu \cdot \theta} = \rho$。 2 番目のケースでは、$\operatorname{cf}(\rho) = \theta$ と $2^\theta < \rho$。 $\rho$ のパート 3 は $\rho^\theta = \rho^+$ になります。
:::

したがって、SCH では、通常の基数の関数 $\kappa \mapsto 2^\kappa$ がすべての権力を決定します。パート 4 は @prop:east-singular に同意し、そこにあるルールには SCH のみが必要であることを示しています。

## 電卓

このプログラムはインデックスでは動作しますが、基数では動作しません。次の形式の順序数 $\alpha < \omega_\omega$ を受け取ります。
$$ \alpha = \omega_k \cdot c_{k + 1} + \dots + \omega_1 \cdot c_2 + \omega \cdot c_1 + c_0 $$ {#eq:east-index}
自然数は $c_i$ です。リスト $(c_0, c_1, \dots, c_{k + 1})$ を保持します。このような 2 つの順序数は、リストが異なる最後の場所で比較されます。 $c_0 > 0$ の場合、$\aleph_\alpha$ は後継枢機卿であり正規です。 $c_0 = 0$ と $\alpha > 0$ の場合、最後の項は、最小の $j$ と $c_{j + 1} > 0$ に対する $\operatorname{cf}(\alpha) = \omega_j$ の共同ファイナリティを決定します。たとえば、$\operatorname{cf}(\aleph_{\omega_2 + \omega_1}) = \aleph_1$。

$E$ のテーブルは、開始値が増加するルールのリストです。ルールには2種類あります。

- 「$2^{\aleph_\alpha} = \aleph_\gamma$」は 1 つの値を与えます。
- 「$2^{\aleph_\alpha} = \aleph_{\alpha + k}$ from $\aleph_\delta$ on with $k \ge 1$」は、次のルールの開始までのすべての通常の基数での値を示します。

::: algorithm alg:east-calculator (アレフのべき乗の計算機)
入力: $E$ のテーブル、および @eq:east-index 形式のインデックス $\alpha$ および $\beta$。出力: $M[G]$ 内の $\aleph_\alpha^{\aleph_\beta} = \aleph_\gamma$ を含むインデックス $\gamma$、または法律に違反するテーブルのルール。

1. 各ルールの最初の値をテストします。それが以前の値より小さい場合、またはその共ファイナリティがその時点の基数より大きくない場合、テーブルを拒否し、ルールに名前を付けます。
2. $2^{\aleph_\beta} = \aleph_\pi$ で $\pi$ を検索します。
1. $\aleph_\beta$ が正規の場合、$\aleph_\pi$ はテーブル内の値、または @thm:east-easton のパート 3 で許可される最小基数になります。
2. $\aleph_\beta$ が単数の場合、$\aleph_\sigma$ が $\delta < \beta$ を持つ $2^{\aleph_\delta}$ の上限となるような $\sigma$ を見つけます。 $\operatorname{cf}(\aleph_\sigma) > \aleph_\beta$の場合は$\pi = \sigma$。そうでない場合は、$\pi = \sigma + 1$。
3. $\alpha \le \pi$ の場合は、$\pi$ と答えます。
4. $\aleph_\beta < \operatorname{cf}(\aleph_\alpha)$ の場合は、$\alpha$ と答えます。そうでない場合は、$\alpha + 1$ と答えてください。
:::

ドメインのすべての枢機卿にとっては、ステップ 1 で十分です。第 2 種の規則では、最初の値は後続の基数であり、後の値も同様であるため、それらにも cofinality の法則が当てはまります。ステップ 2 は、通常の $\aleph_\beta$ の場合は @thm:east-easton、単数形の場合は @prop:east-singular です。ステップ 3 と 4 は、@prop:east-powers の最初の 3 つの部分です。 @prop:east-sch-models による $M[G]$ では SCH が true であるため、これらを使用できます。 @fig:east-calculator はすべての決定を示します。

::: figure fig:east-calculator {fig=f9-east-calculator width=0.95}
$\aleph_\alpha^{\aleph_\beta}$の計算機の決定。上の質問では、$\pi$ と $2^{\aleph_\beta} = \aleph_\pi$ が見つかります。下の質問は $\aleph_\alpha$ とそれを比較しています。マークされたパスは、$2^{\aleph_0} = \aleph_3$ および $2^{\aleph_1} = \aleph_5$ を含むモデルの $\aleph_\omega^{\aleph_1}$ の計算です。
:::

計画 $E(\aleph_0) = \aleph_\omega$ の場合、プログラムは「ルール 0: cf(aleph_w) は aleph_0 より大きくありません」と答えます。これがステップ 2 です。$\beta$ の代わりに $a$ を使用します。関数 `below` は最高値を見つけます。

```go file=examples/F9/easton/calculator.go region=two
if a.Regular() {
    return t.regular(a)
}
s := t.below(a) // aleph_s is the supremum of 2^aleph_b for b < a
if a.Less(s.Cof()) {
    return s
}
return s.Plus(1)
```

ステップ 3 と 4 は 1 つの `switch` です。

```go file=examples/F9/easton/calculator.go region=power
p := t.Two(b)
switch {
case a.Cmp(p) <= 0: // aleph_a <= 2^aleph_b
    return p
case b.Less(a.Cof()): // aleph_b < cf(aleph_a)
    return a
default:
    return a.Plus(1)
}
```

::: example ex:east-table (5 つのモデルの機能)
行は GCH モデル上の Easton 関数であり、列は基数 $\kappa$ です。プログラムは $2^\kappa$ を見つけます。

|イーストン関数 | $\aleph_0$ | $\aleph_1$ | | | |
|---|---|---|---|---|---|
|なし (GCH) | $\aleph_1$ | $\aleph_2$ | | | |
| $\aleph_0 \mapsto \aleph_3$、$\aleph_1 \mapsto \aleph_5$ | | | | $\aleph_{\omega + 1}$ | $\aleph_{\omega + 2}$ |
| $\aleph_\alpha \mapsto \aleph_{\alpha + 2}$ | $\aleph_2$ | | | | $\aleph_{\omega + 3}$ |
| $\aleph_n \mapsto \aleph_{\omega + 1}$ | $\aleph_{\omega + 1}$ | | | | $\aleph_{\omega + 2}$ |
| $\aleph_0 \mapsto \aleph_{\omega_1}$ | $\aleph_{\omega_1}$ | | | | $\aleph_{\omega_1 + 1}$ |

4 行目の場合、@thm:east-easton のパート 3 が他の $\aleph_n$ で同じ値を与えるため、$\aleph_0$ の 1 つのルールで十分です。

2 行目のモデルでは、プログラムは他の基底を使用して次のべき乗も求めます。
$$ \aleph_2^{\aleph_0} = \aleph_3, \quad \aleph_4^{\aleph_0} = \aleph_4, \quad \aleph_4^{\aleph_1} = \aleph_5, \quad \aleph_\omega^{\aleph_0} = \aleph_\omega^{\aleph_1} = \aleph_{\omega + 1}, \quad \aleph_{\omega_1}^{\aleph_0} = \aleph_{\omega_1}, \quad \aleph_{\omega_1}^{\aleph_1} = \aleph_{\omega_1 + 1} . $$
最初の 3 つの値は @ex:east-powers と一致します。
:::

プログラムのテストでは、これらの値以上の値がチェックされます。 11 のテーブルと多くのインデックスのペアについて、$\kappa^{\operatorname{cf}(\kappa)} > \kappa$ とハウスドルフの公式という 2 つの法則がチェックされます。

プログラムはイーストンのモデルについて答えます。特定の大きな基数が一貫している場合、SCH が失敗し、それらに応答できない ZFC のモデルが存在します。このようなモデルでは、通常の基数での値は $\aleph_\omega$ のパワーを決定せず、この種のテーブルでは十分ではありません。

::: check chk:east-computing
1. $\aleph_n \mapsto \aleph_{\omega + 1}$ のモデルの $\aleph_3^{\aleph_\omega}$ の手順に従ってください。
2. $\aleph_{\omega_1 \cdot 2 + \omega}$ と $\aleph_{\omega_3}$ の共終性を求めます。
3. テーブルには、$\aleph_0$ 以降の $2^{\aleph_\alpha} = \aleph_{\alpha + 3}$ および $2^{\aleph_4} = \aleph_5$ のルールがあります。どの法律に違反するのでしょうか？
4. GCH では、$\alpha \le \omega$ はどの $\aleph_\alpha^{\aleph_0} \ne \aleph_\alpha$ ですか?
:::
