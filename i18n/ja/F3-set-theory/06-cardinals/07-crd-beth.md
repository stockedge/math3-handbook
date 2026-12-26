---
title: ベス数と分析のサイズ
---

アレフは無限の枢機卿を順番に次々と列挙します。冪集合には、$\kappa \mapsto 2^\kappa$ というステップで上がる別のリストが表示されます。このセクションでは、そのリスト、ベス番号を定義し、その最初の段の分析セットのサイズを見つけます。

## ベスの数字

::: definition def:crd-beth (ベス番号)
順序数 $\alpha$ の再帰により、次のようになります。

1. $\beth_0 = \aleph_0$;
2. $\beth_{\alpha + 1} = 2^{\beth_\alpha}$;
3. 極限順序数 $\lambda$ の場合は $\beth_\lambda = \sup \{\beth_\alpha : \alpha < \lambda\}$。

基数 $\beth_\alpha$ は、インデックス $\alpha$ の **ベス番号** です。
:::

::: lean def:crd-beth
:::

つまり、$\beth_1 = 2^{\aleph_0} = \mathfrak{c}$、および$\beth_2 = 2^{\mathfrak{c}}$です。文字 $\beth$ は、ヘブライ語アルファベットの $\aleph$ に次ぐ 2 番目の文字です。カントールの定理によれば、$\beth_\alpha < \beth_{\alpha + 1}$、写像 $\alpha \mapsto \beth_\alpha$ は、アレフの場合と同様、通常の関数です。

$\alpha$、$\aleph_\alpha \le \beth_\alpha$ の誘導により。 $\alpha = 0$ の場合は方程式です。 $\aleph_\alpha \le \beth_\alpha$ の場合、$\aleph_{\alpha + 1}$ は $\aleph_\alpha$ および $\beth_{\alpha + 1} > \beth_\alpha \ge \aleph_\alpha$ より大きい最小基数です。つまり$\aleph_{\alpha + 1} \le \beth_{\alpha + 1}$。限界は両側で最高のものとなります。

*一般化連続体仮説* では、各 $\alpha$ に対する $\aleph_\alpha = \beth_\alpha$、つまり $2^{\aleph_\alpha} = \aleph_{\alpha + 1}$ が求められます。 ZFC はこの声明もその否定も証明していません。第 8 章では、ZFC が $2^\kappa$ の力について何を証明しているかを述べています。

## 分析のサイズ

@fig:crd-beth-ladder が示すように、一連の分析はベスはしごの最初の 3 段に位置します。 @prop:crd-continuumの$|\mathbb{N}| = |\mathbb{Q}| = \beth_0$と$|\mathbb{R}| = |\mathbb{R}^n| = \beth_1$があります。次の段のセットは、すべての関数とすべてのサブセットのセットです。

::: figure fig:crd-beth-ladder {fig=f3-crd-beth-ladder width=1}
ベス番号は $\beth_0$、$\beth_1$、$\beth_2$ で、それぞれにそのサイズの分析セットが含まれます。各段は、その下の段の冪集合です。
:::

::: proposition prop:crd-continuous-functions (連続関数)
$\mathbb{R}$ から $\mathbb{R}$ までの連続関数のセット $C(\mathbb{R})$ は、サイズ $\mathfrak{c}$ を持ちます。 $\mathbb{R}$から$\mathbb{R}$までの全機能のセット$\mathbb{R}^{\mathbb{R}}$はサイズ$2^{\mathfrak{c}}$となります。
:::

::: proof
$\mathbb{Q}$ で一致する 2 つの連続関数は、どこでも一致します。各実数 $x$ は、有理数 $q_n$ および $f(x) = \lim f(q_n) = \lim g(q_n) = g(x)$ のシーケンスの極限です。したがって、マップ $f \mapsto f \restriction \mathbb{Q}$ は $C(\mathbb{R})$ から ${}^{\mathbb{Q}}\mathbb{R}$ への注入であり、

$$
|C(\mathbb{R})| \le \mathfrak{c}^{\aleph_0} = (2^{\aleph_0})^{\aleph_0} = 2^{\aleph_0 \cdot \aleph_0} = \mathfrak{c}。
$$

定数関数は $\mathfrak{c}$ 連続関数を与えるので、$|C(\mathbb{R})| = \mathfrak{c}$ になります。すべての機能、$|\mathbb{R}^{\mathbb{R}}| = \mathfrak{c}^{\mathfrak{c}}$、および

$$
2^{\mathfrak{c}} \le \mathfrak{c}^{\mathfrak{c}} \le (2^{\mathfrak{c}})^{\mathfrak{c}} = 2^{\mathfrak{c} \cdot \mathfrak{c}} = 2^{\mathfrak{c}},
$$

@prop:crd-power-laws と @thm:crd-hessenberg による。
:::

::: lean prop:crd-continuous-functions
:::

したがって、$C(\mathbb{R})$ は横木 $\beth_1$ 上にあり、$\mathbb{R}^{\mathbb{R}}$ は横木 $\beth_2$ 上にあります。 $\mathbb{R}$ から $\mathbb{R}$ までのほとんどの関数は、サイズの点で連続的ではありません。連続的な関数は、より小さい基数 $\mathfrak{c} < 2^{\mathfrak{c}}$ のセットを形成します。

::: example ex:crd-open-sets ($\mathbb{R}$ の開集合)
$\mathbb{R}$ の各開集合 $U$ は、$U$ にある有理端を持つ開区間 $(p, q)$ の和集合です。したがって、$U$ は $\{(p, q) \in \mathbb{Q}^2 : (p, q) \subseteq U\}$ のセットによって修正されます。これにより、オープン セットから $\mathcal{P}(\mathbb{Q}^2)$ (サイズ $2^{\aleph_0} = \mathfrak{c}$ のセット) への注入が行われます。 $x \in \mathbb{R}$ のオープン セット $(x, \infty)$ はすべて異なるため、正確に $\mathfrak{c}$ のオープン セットが存在します。それらの補数は、$\mathfrak{c}$ 閉集合が存在することを示しています。
:::

$\mathbb{R}$ の $2^{\mathfrak{c}}$ サブセットがあるため、$\mathbb{R}$ のほとんどのサブセットは開いておらず、閉じられていません。同じカウントは、$\mathbb{R}$ の可算サブセットが $\mathfrak{c}$ のみであることを示しています。それぞれがシーケンスの範囲であり、$\mathfrak{c}^{\aleph_0} = \mathfrak{c}$ シーケンスが存在します。

::: check chk:crd-beth
1. $\mathcal{P}(\mathcal{P}(\mathbb{N}))$ のサイズはどのベス番号ですか?
2. $|C([0, 1])|$ は $\mathfrak{c}$ より小さいですか、等しいですか、それとも大きいですか?
3. 一般化された連続体仮説の下では、アレフとしての $\beth_3$ とは何ですか?
:::
