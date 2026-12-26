---
title: 演習
---

これらの演習では、$M$ は ZFC の可算推移モデルです。

::: exercise exr:east-second-value {level=1}
$2^{\aleph_0} = \aleph_4$ にしましょう。 2 つの法律で $2^{\aleph_1}$ が認められるのは、$\aleph_3$、$\aleph_4$、$\aleph_5$、$\aleph_\omega$、$\aleph_{\omega + 1}$、$\aleph_{\omega_1}$、$\aleph_{\omega_2}$ のどれですか?許可される値をすべて説明します。
:::

::: exercise exr:east-omega-one {level=1}
$2^{\aleph_0} = \aleph_{\omega_1}$ が 2 つの法律のどちらにも違反していないことを示します。 $2^{\aleph_0}$ より小さい単数基数はありますか? 2 つの法律で $2^{\aleph_1}$ に許可される最小値はいくらですか?
:::

::: exercise exr:east-cube {level=1}
$2^{\aleph_0} = \aleph_2$ にしましょう。 ZFC で $\aleph_2^{\aleph_0}$ と $\aleph_3^{\aleph_0}$ を計算します。すべての $n \ge 2$ の $\aleph_n^{\aleph_0}$ とは何ですか?
:::

::: exercise exr:east-bad-tables {level=1}
これら 4 つの計画のうち 3 つはイーストンの機能ではありません。それらを見つけて、どの枢機卿について共同最終性の法則が失敗するかを答えてください。

1. $E(\aleph_0) = \aleph_2$と$E(\aleph_1) = \aleph_{\omega_1}$。
2. すべての $n \in \omega$ には $E(\aleph_n) = \aleph_{\omega_n}$。
3. すべての $n \in \omega$ には $E(\aleph_n) = \aleph_{\omega_{n + 1}}$。
4. $E(\aleph_{\omega + 1}) = \aleph_{\omega_5 + \omega}$。
:::

::: exercise exr:east-upper-values {level=2}
$M$、$\kappa$、$\lambda$、$G$ を @thm:east-one と同様にします。

1. $\kappa = \aleph_2$ と $\lambda = \aleph_{\omega_4}$ とします。すべての無限基数 $\mu$ について、$M[G]$ 内の $2^\mu$ を見つけます。
2. $M[G]$ では、基数 $\mu$ と $2^\mu \ne \mu^+$ が、まさに $\mu$ と $\kappa \le \mu < \lambda$ および $\mu^+ \ne \lambda$ であることを示します。
:::

::: exercise exr:east-equal-powers {level=2}
$M$ で GCH を true とします。拡張機能で $2^{\aleph_0} = 2^{\aleph_1} = \aleph_2$ が true となるようなポセットを見つけます。このモデルには $\mathcal{P}(\omega)$ から $\mathcal{P}(\omega_1)$ への全単射はありますか?
:::

::: exercise exr:east-strict {level=2}
CH が false である $2^{\aleph_0} < 2^{\aleph_1}$ のモデルを探します。

1. ドメインに 2 つの要素がある Easton 関数を含む関数を見つけます。
2. 適切な $\lambda$ については、GCH のモデル上で $\operatorname{Fn}(\lambda \times \omega, 2)$ を持つものを見つけます。どの$\lambda$を使用できますか?
:::

::: exercise exr:east-size {level=2}
GCH を true とし、$E$ を Easton 関数とします。

1. $\lambda \in \operatorname{dom}(E)$ にしましょう。 $|\mathbb{P}_E^{\le \lambda}| = E(\lambda)$ を表示します。
2. すべての $n \in \omega$ を $E(\aleph_n) = \aleph_{n + 2}$ とします。 $|\mathbb{P}_E| = \aleph_{\omega + 1}$ を表示します。
:::

::: exercise exr:east-constant {level=2}
1. $M$ で GCH を true とします。すべての $n \in \omega$ が $2^{\aleph_n} = \aleph_{\omega + 1}$ となる同じ基数を持つ拡張子を見つけます。その中で$2^{\aleph_{\omega + 1}}$を見つけてください。
2. ZFC で表示: すべての $n \in \omega$ が $2^{\aleph_n} = \aleph_{\omega + 1}$ の場合は、$2^{\aleph_\omega} = \aleph_{\omega + 1}$。
:::

::: exercise exr:east-strong-limit {level=2}
$\kappa$ を共終性 $\omega_1$ の強い制限基数とし、すべての無限 $\mu < \kappa$ に対して $2^\mu = \mu^+$ とします。 $\kappa^{\aleph_1} = 2^\kappa = \kappa^+$ と $\kappa^{\aleph_0} = \kappa$ を表示します。
:::

::: exercise exr:east-konig-check {level=2}
@thm:cof-power-cof によって、$\kappa^{\operatorname{cf}(\kappa)} > \kappa$ になります。 @alg:east-calculator のステップから、ステップ 1 を通過した各テーブルについて、その答えがこれを満たすことを直接示します。$\kappa = \aleph_\alpha$ の場合は、$\aleph_\beta = \operatorname{cf}(\aleph_\alpha)$ とし、答えが $\alpha$ より大きいことを示します。
:::

::: exercise exr:east-gimel {level=2}
*gimel 関数*は、無限基数 $\kappa$ を $\kappa^{\operatorname{cf}(\kappa)}$ に送信します。 ZFC で連続体関数を決定することを示します。

1. $\kappa$ が通常の場合は、$2^\kappa = \kappa^{\operatorname{cf}(\kappa)}$ になります。
2. $\kappa$ を単数形とし、$\rho = 2^{<\kappa}$ とします。一部の $\mu < \kappa$ が $2^\mu = \rho$ の場合は、$2^\kappa = \rho$。そうでない場合は、$2^\kappa = \rho^{\operatorname{cf}(\rho)}$。
:::

::: exercise exr:east-count-lists {level=2 compute=true}
$\aleph_0, \aleph_1, \aleph_2, \aleph_3$ の 2 つの法則を満たす 4 つのインデックスのリストを 1 から 6 まで数えます。

1. すべての $6^4$ リストをテストするプログラムを作成します。
2. 手で番号を見つけてください。 $a_n(v)$ を、最後のインデックスが $v$ である $\aleph_0, \dots, \aleph_n$ の適切なリストの数とします。 $a_n(u)$ という数字から $a_{n + 1}(v)$ を得るにはどうすればよいですか?
:::

::: exercise exr:east-inaccessible {level=3}
$M$ で GCH が true であるとし、$\theta$ が $M$ の最初のアクセスできない基数であるとします。

1. $\theta$ が最初のアクセスできない基数であり、GCH が失敗する最小の無限基数である同じ基数を持つ拡張機能を見つけます。
2. すべての通常の $\kappa < \theta$ を $E(\kappa) = \kappa^{++}$ とし、$M$ ではなく $\mathbb{P}_E^M$ では $G$ を汎用とします。 $\theta$ は $M[G]$ ではまだアクセスできませんか? $2^\theta$ を見つけます。
:::

::: exercise exr:east-class-countable {level=3}
$\mathbb{P}$ を、すべての $(\alpha, n) \in \operatorname{dom}(p)$ の $\operatorname{dom}(p) \subseteq \mathrm{Ord}^M \times \omega$ および $p(\alpha, n) < \alpha$ を持つ $M$ のすべての有限関数 $p$ のクラスとします。注文は$\supseteq$です。 $G$ を、パラメーターを使用して $M$ で定義可能な $\mathbb{P}$ の各密なサブクラスを満たす $\mathbb{P}$ のフィルターとし、$M[G]$ をすべての名前の値のセットとします。

1. $M[G]$ の各順序数が $M[G]$ で数えられることを示します。
2. $M$ の順序数 $\beta$ の場合、$G_\beta$ を $\operatorname{dom}(p) \subseteq \beta \times \omega$ を含むすべての $p \in G$ のセットとします。 $M[G_\beta]$ が ZFC のモデルであり、$M[G]$ がこれらのモデルの和集合であることを示します。
3. $\mathcal{P}(\omega)$ が $M[G]$ に存在しないことを示します。したがって、べき集合公理は失敗します。
:::

::: exercise exr:east-silver-two {level=3}
すべての $\alpha < \omega_1$ を $2^{\aleph_\alpha} = \aleph_{\alpha + 2}$ とします。 $2^{\aleph_{\omega_1}} \le \aleph_{\omega_1 + 2}$ を表示します。まず、最大 $\kappa_\alpha^{++}$ のサイズの集合 $A_\alpha$ に対する @lem:east-next-values のような補題を証明します。
:::

::: exercise exr:east-increasing {level=4 source=shelah1994}
$\Pi$ を、すべての $n$ に対する $f(n) < \omega_n$ を持つ $\omega$ 上のすべての関数 $f$ のセットとする。 $f, g \in \Pi$ の場合、有限多数の $n$ を除くすべての $f(n) < g(n)$ の場合は $f <^* g$ と書き込みます。

1. $B \subseteq \Pi$を$|B| \le \aleph_\omega$にしましょう。すべての $f \in B$ に対して $f <^* g$ を含む $g \in \Pi$ を検索します。
2. すべての $\eta < \xi$ に対して、$f_\eta <^* f_\xi$ を使用して $\Pi$ にシーケンス $(f_\xi)_{\xi < \omega_{\omega + 1}}$ を構築します。
3. $2^{\aleph_\omega} = \aleph_{\omega + 1}$ と仮定します。各 $h \in \Pi$ がいくつかの $\xi$ に対して $h <^* f_\xi$ を満たすような順序を選択できることを示します。
4. パート 3 の証明では、$2^{\aleph_\omega}$ に関する仮説を使用します。 Shelah は ZFC で、$\omega_n$ と $n \in A$ の積が両方の特性を持つ長さ $\omega_{\omega + 1}$ のシーケンスを持つような無限集合 $A \subseteq \omega$ が存在することを証明しました。それについてはソースを読んでください。 $C$ をこの製品の関数のセットとし、製品の各関数が $C$ の一部のメンバー $<^*$ となるようにします。シェラの定理を使用して、$|C| \ge \aleph_{\omega + 1}$ を示します。
:::

::: exercise exr:east-lean {level=2 lean=true}
Mathlib を使用して、Leanで @prop:east-laws の 2 つの法則を証明します。次に、2番目から$2^{\aleph_0} \ne \aleph_\omega$を証明します。
:::

## それについて話してください

- $2^{\aleph_0}$ は $\aleph_{\omega + 1}$ にはなり得るが、$\aleph_\omega$ にはなり得ない理由を友人に説明してください。
- 2 人の建築業者が同じ家で作業し、そのうちの 1 人がもう 1 人の建築物を破壊します。イーストンの補題は 2 つのポーズについて何を示していますか?
- *教えてください。* @ex:east-table の表を使用して、$\aleph_1$ の 1 つの値が、より大きな基数での値をどのように変更するかを示します。
- GCH は自然の法則ですか?この章のモデルのうち、あなたにとって自然なものはどれですか?またその理由は何ですか?
- プロジェクト: 特異値とジャンプを含むプログラム用の長いテーブルを作成し、実行する前にその答えを 10 乗で予測します。
