---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:east-opening
1. 1 番目と 4 番目のリスト。 $(1, 3, 2, 5)$ では値が減少します。 $(1, 2, \omega, \omega + 1)$ では、$\aleph_2$ の値は共終性 $\aleph_0$ を持ちます。 4 番目のリスト $\operatorname{cf}(\aleph_{\omega_2}) = \aleph_2 > \aleph_1$ と次の 2 つの値は正規であり、十分な大きさです。
2. $\aleph_{\omega_1 \cdot 2}$ の共同ファイナリティは $\aleph_1$ です。したがって、法律は $2^{\aleph_0}$ についてはこれを除外しませんが、共同ファイナリティの法則は $2^{\aleph_1}$ については除外します。
3. 命令 $2^{\aleph_0} \le \aleph_5$ の法則によります。つまり、$\aleph_1, \dots, \aleph_5$の1つです。法律はそれらを一切排除しません。
4. $\kappa = \aleph_0$ と $\lambda = \aleph_1$ を $2^{\aleph_0} = 2^{\aleph_1}$ と組み合わせます。 $\aleph_0$ の法則は少なくとも $\aleph_1$ のコファイナリティを与え、$\aleph_1$ の法則は少なくとも $\aleph_2$ を与えます。たとえば、共通の値は $\aleph_{\omega_1}$ ではありません。
:::

::: answer chk:east-one
1. $\operatorname{cf}(\lambda) = \aleph_1$。つまり、$2^{\aleph_0} = \aleph_{\omega_1}$、$2^{\aleph_1} = \aleph_{\omega_1 + 1}$、$2^{\aleph_{\omega_1}} = \aleph_{\omega_1 + 1}$です。
2. 各アンチチェーンのサイズは最大で $\kappa$ および $\kappa \le \mu$ です。
3. @thm:pcar-add-subsets までに基数は保存され、$2^{\aleph_1} \ge \aleph_\omega$ になります。共終の法則では $\aleph_\omega$ は除外されるため、$2^{\aleph_1} \ge \aleph_{\omega + 1}$ になります。 $M$ では、ポーズセットには最大でも $\aleph_\omega^{\aleph_1} = \aleph_{\omega + 1}$ 要素があり、$\aleph_{\omega + 1}^{\aleph_1} = \aleph_{\omega + 1}$ から @prop:cof-gch-powers までの要素があります。したがって、@prop:pcar-power-bound は $2^{\aleph_1} \le \aleph_{\omega + 1}$ になります。
:::

::: answer chk:east-two
1. $\omega_3$のみ。 $M[G_0]$ には $2^{<\omega_2} = 2^{\aleph_1} = \aleph_3$ があります。ポセットは $\omega_2$ で閉じられているため、$\omega_1$ と $\omega_2$ は生き残ります。最初の行には、$2^{\omega_1}$ 内のすべての $\aleph_3$ 関数が $\omega_2$ ステップでリストされているため、$\omega_3$ のサイズは $\aleph_2$ になります。 $\omega_4$ チェーン条件は残りを保存します。
2. $2^{\aleph_2} = \aleph_3$。証明と同様に、$M[G_0]$ の境界を使用しますが、今度は $\omega_4$ を使用します。そこには$\aleph_5^{\aleph_4} = 2^{\aleph_4} = \aleph_5$があります。したがって、$\mathcal{P}(\omega_4)$ の悪いモデルには最大でも $|\omega_5|$ 要素が含まれており、$\omega_5$ はその 3 番目の不可算基数です。
3. 最初に $\operatorname{Fn}(\omega_4 \times \omega_1, 2, \omega_1)$、次に $\operatorname{Fn}(\omega_2 \times \omega, 2)$ という 2 つのステップで十分です。最初のステップ $2^{\aleph_1} = 2^{\aleph_2} = \aleph_4$ の後。 2 番目のステップでは、カウントは $\aleph_2^{\aleph_0} = \aleph_2$ と $\aleph_2^{\aleph_1} = \aleph_2^{\aleph_2} = \aleph_4$ です。
4. $\aleph_7^{\aleph_1} = \aleph_7 \cdot \aleph_6 \cdot \aleph_5^{\aleph_1} = \aleph_7$、$\aleph_5^{\aleph_1} = (2^{\aleph_1})^{\aleph_1} = \aleph_5$以降。
:::

::: answer chk:east-lemma
1. 「1 つの値」では、再帰は可算ステージ $\zeta$ で停止する必要はありません。最初の座標のアンチチェーンのサイズは $\aleph_1$ にすることができ、$\mathbb{Q}$ は 2 番目の座標の下限を持つ必要がありません。
2. はい。 $\omega$ から $M[G \times H]$ 内の $\omega_1^M$ へのマップは、補題のパート 2 により $M[G]$ になります。 $\mathbb{P}$のcccはこれを除きます。
3. はい。 $\lambda = \aleph_0$ とし、$\mathbb{P}_1$ の汎用関数の行を取得します。 $M$にはない、$M[H]$の$\omega_1$から2までの機能です。 $M[G]$ の場合は、@thm:pcar-product の $M[G] \cap M[H] = M$ になります。
4. シーケンス全体の下限を使用することはありません。各ステップ $\xi < \lambda^+$ では、以前の条件の境界を使用します。 2 つのインデックス $\eta < \xi$ の場合、条件 $q_\xi$ で十分です。
:::

::: answer chk:east-product
1. $\mathbb{P}_0 \times \mathbb{P}_1$ では、未定義の $p(\kappa)$ と $p(\kappa) = \emptyset$ の差分までが条件のペアとなります。サポートは有限であるため、すべてが許可されます。
2. どちらもそうではありません。 $\aleph_\omega$ の共同ファイナリティは $\aleph_0$ です。 $\aleph_{\omega_n}$ の共ファイナリティは $\aleph_n$ であり、$\aleph_n$ より大きくなければなりません。
3. 座標は $\aleph_0$ と $\aleph_1$、ポーズセットは $\operatorname{Fn}(\omega_2 \times \omega, 2)$ と $\operatorname{Fn}(\omega_3 \times \omega_1, 2, \omega_1)$ です。 $\aleph_2$ チェーン条件を持っています。
4. ポセット $\operatorname{Fn}(E(\lambda) \times \lambda, 2, \lambda)$ は $\lambda^+$ で閉じられていません。 $\xi < \lambda$ の場合、$p_\xi$ の値はすべて $(0, \eta)$ と $\eta < \xi$ で 0 になります。この長さ $\lambda$ のシーケンスには、境界には $\lambda$ 要素が含まれるため、下限はありません。
:::

::: answer chk:east-theorem
1. $2^{\aleph_1} = \aleph_2$。$\aleph_2$ は $\aleph_1$ より大きいため、通常で少なくとも $E(\aleph_0)$。 $\aleph_3$ の場合、共ファイナリティが $\aleph_3$ よりも大きい少なくとも $\aleph_{\omega_3}$ の基数が必要です。 $\aleph_{\omega_3 + 1}$です。同じ枢機卿は $2^{\aleph_4}$ です。
2. $\kappa \in \operatorname{dom}(E)$ に対する方程式 $\nu = E(\kappa)$。 $\mu \le \kappa$ には $E(\kappa) \ge E(\mu)$ を使用します。
3. はい、たとえば $\theta = |\mathbb{P}_E|^+$ の場合、$\mathbb{P}_E$ が無限の場合です。このような大きな $\theta$ は、小さな枢機卿を保存するのには役立ちません。
4. ポセットは $\aleph_{\omega + 1}$ で閉じています。したがって、@thm:pcar-closed によって、$\aleph_n$ は新しいサブセットを取得せず、$\aleph_{\omega + 1}$ までの基数は失われません。
:::

::: answer chk:east-class
1. 名前 $\tau$ の値は、最大でも $\tau$ のランクであり、これは $M$ の順序数です。セット $g$ には、$M$ のすべての順序数 $\beta$ に対するペア $(n, \beta)$ が含まれています。したがって、そのランクは $M$ の各順序数よりも大きくなります。
2. ステップ 1 はすでに失敗しています。 $G \cap \operatorname{Fn}(\omega, \alpha)$ のセットは、$\operatorname{Fn}(\omega, \alpha)$ の汎用フィルターではありません。$g(n) \ge \alpha$ を持つ $n$ があり、$n$ の値を決定する $G \cap \operatorname{Fn}(\omega, \alpha)$ の要素がないためです。セットやクローズドクラスへのカットはありません。
3. 各条件は $M$ の要素なので、$M$ のセットになります。ドメインが $M$ の適切なクラスである関数は、$M$ の要素ではありません。
:::

::: answer chk:east-singular
1. すべての $2^{\aleph_n}$ は $\aleph_{\omega + 3}$ です。これは、$\aleph_\omega$ より上の通常の枢機卿です。つまり、$2^{\aleph_\omega} = \aleph_{\omega + 3}$。
2. ここでは $\rho = \aleph_{\omega_1}$ とコファイナリティ $\aleph_1$ です。つまり、$2^{\aleph_{\omega_1}} = \aleph_{\omega_1 + 1}$。
3. $f(\alpha) < \kappa_{r(\alpha)}$ で $r(\alpha) < \alpha$ を検索します。この場合、$\kappa_\alpha$ は以前の $\kappa_\beta$ の上限でなければなりません。
4. いいえ。最高値 $\aleph_{\omega_1}$ の連続増加シーケンスでは、制限値 $\alpha$ を持つ基数 $\kappa_\alpha$ が制限基数です。したがって、後継枢機卿 $\kappa_\alpha$ がいる場所は固定セットではありません。
:::

::: answer chk:east-computing
1. $\aleph_\omega$ は単数です。 $2^{\aleph_n}$ の上限は $\aleph_{\omega + 1}$ なので、$\sigma = \omega + 1$ になります。その共終性は $\aleph_\omega$ より大きいため、$\pi = \omega + 1$ になります。 $3 \le \omega + 1$ なので、答えは $\aleph_{\omega + 1}$ です。
2. $\aleph_0$と$\aleph_3$。
3. 秩序の法則。最初のルールでは、$2^{\aleph_3} = \aleph_6$ と $\aleph_5 < \aleph_6$ が与えられます。
4. $\alpha = 0$および$\alpha = \omega$のみ。値は $\aleph_1$ および $\aleph_{\omega + 1}$ です。 $1 \le n < \omega$ の場合、$n \ge 2$ の場合、ステップ 4 では $\aleph_n^{\aleph_0} = \aleph_n$ が得られ、ステップ 3 では $\aleph_1^{\aleph_0} = 2^{\aleph_0} = \aleph_1$ が得られます。
:::

## 演習

::: solution exr:east-second-value
法律では、少なくとも $\aleph_4$ の値と少なくとも $\aleph_2$ のコファイナリティが求められます。枢機卿 $\aleph_4$、$\aleph_5$、$\aleph_{\omega + 1}$ は通常で十分な大きさであり、$\operatorname{cf}(\aleph_{\omega_2}) = \aleph_2$ です。したがって、これらの 4 つは許可されます。基数 $\aleph_3$ は小さすぎるため、$\aleph_\omega$ と $\aleph_{\omega_1}$ には共ファイナリティ $\aleph_0$ と $\aleph_1$ があります。一般に、許可される値は基数 $\nu \ge \aleph_4$ と $\operatorname{cf}(\nu) \ge \aleph_2$ です。
:::

::: solution exr:east-omega-one
$\operatorname{cf}(\aleph_{\omega_1}) = \aleph_1 > \aleph_0$ であるため、共終性の法則は $\aleph_0$ で成り立ち、順序の法則は 1 つの値については何も述べません。 $\aleph_\alpha$ を $\alpha < \omega_1$ で単数形とします。すると、$\alpha$ は可算極限順序数なので、$\operatorname{cf}(\aleph_\alpha) = \operatorname{cf}(\alpha) = \omega$ となります。したがって、より小さい単数基数は不可能です。 $2^{\aleph_1}$ の場合、法律では少なくとも $\aleph_{\omega_1}$ と少なくとも $\aleph_2$ のコファイナリティが求められます。最もそのような枢機卿は $\aleph_{\omega_1 + 1}$ です。
:::

::: solution exr:east-cube
$\aleph_2^{\aleph_0} = (2^{\aleph_0})^{\aleph_0} = 2^{\aleph_0} = \aleph_2$。ハウスドルフの公式では $\aleph_3^{\aleph_0} = \aleph_3 \cdot \aleph_2^{\aleph_0} = \aleph_3$ が得られます。同じく$\aleph_{n + 1}^{\aleph_0} = \aleph_{n + 1} \cdot \aleph_n^{\aleph_0}$。誘導により、すべての $n \ge 2$ に対して $\aleph_n^{\aleph_0} = \aleph_n$。
:::

::: solution exr:east-bad-tables
プラン 1、2、および 4 は Easton の機能ではありません。

1. $\operatorname{cf}(\aleph_{\omega_1}) = \aleph_1$ 以降、共ファイナリティの法則は $\aleph_1$ で失敗します。
2. $\operatorname{cf}(\aleph_{\omega_n}) = \aleph_n$ なので、法律は $\aleph_n$ ごとに失敗します。 $n = 0$ の場合、値は $\aleph_\omega$ です。
3. $\operatorname{cf}(\aleph_{\omega_{n + 1}}) = \aleph_{n + 1} > \aleph_n$、値が増加します。つまり、これはイーストン関数です。
4. $\operatorname{cf}(\aleph_{\omega_5 + \omega}) = \aleph_0$ なので、法律は $\aleph_{\omega + 1}$ で失敗します。
:::

::: solution exr:east-upper-values
1. $\operatorname{cf}(\lambda) = \aleph_4$。 $2^{\aleph_0} = \aleph_1$と$2^{\aleph_1} = \aleph_2$があります。 $\mu = \aleph_2$ および $\mu = \aleph_3$ の場合、$\lambda$ の共終結性は $\mu$ より大きいため、$2^\mu = \aleph_{\omega_4}$ になります。 $\aleph_4 \le \mu < \aleph_{\omega_4}$の場合は$2^\mu = \aleph_{\omega_4 + 1}$があります。 $\mu \ge \aleph_{\omega_4}$ には $2^\mu = \mu^+$ があり、$\mu = \aleph_{\omega_4}$ にはこれも $\aleph_{\omega_4 + 1}$ です。
2. $\mu < \kappa$ および $\mu \ge \lambda$ の場合、定理により $2^\mu = \mu^+$ が得られます。 $\kappa \le \mu < \lambda$にしましょう。 $\mu^+ = \lambda$ の場合、$\lambda$ は通常で、$\operatorname{cf}(\lambda) > \mu$ です。つまり$2^\mu = \lambda = \mu^+$。 $\mu^+ \ne \lambda$の場合は$\mu^+ < \lambda \le 2^\mu$。
:::

::: solution exr:east-equal-powers
$\operatorname{Fn}(\omega_2 \times \omega, 2)$ を例に挙げます。これは、@thm:east-one に $\kappa = \aleph_0$ および $\lambda = \aleph_2$ を加えたものです。 $\aleph_2$ の共ファイナリティは、$\aleph_0$ および $\aleph_1$ よりも大きくなります。つまり$2^{\aleph_0} = 2^{\aleph_1} = \aleph_2$。はい、このモデルでは両方のセットのサイズが $\aleph_2$ であるため、全射が存在します。
:::

::: solution exr:east-strict
1. $E(\aleph_0) = \aleph_2$ と $E(\aleph_1) = \aleph_3$ とします。これはイーストン関数です。 @thm:east-eastonには$2^{\aleph_0} = \aleph_2 < \aleph_3 = 2^{\aleph_1}$のモデルがあります。
2. @thm:east-one と $\kappa = \aleph_0$ を組み合わせると、$\operatorname{cf}(\lambda) > \aleph_0$、次に $2^{\aleph_0} = \lambda$ が必要になります。 $\lambda = \aleph_1$ の場合、CH は true です。 $\lambda > \aleph_1$ の場合、$\operatorname{cf}(\lambda) > \aleph_1$ の場合は $2^{\aleph_1} = \lambda$、$\operatorname{cf}(\lambda) = \aleph_1$ の場合は $2^{\aleph_1} = \lambda^+$ があります。したがって、共同ファイナリティ $\aleph_1$ の基数 $\lambda > \aleph_1$ が使用されます。最小は$\aleph_{\omega_1}$です。 $2^{\aleph_0} = \aleph_{\omega_1}$ と $2^{\aleph_1} = \aleph_{\omega_1 + 1}$ が与えられます。
:::

::: solution exr:east-size
1. @thm:east-easton の証明は、$|\mathbb{P}_E^{\le \lambda}| \le \nu$ と $\nu = E(\lambda)$ を示します。 $\alpha < E(\lambda)$ の場合、$p_\alpha$ にドメイン $\{\lambda\}$ と値 $p_\alpha(\lambda) = \{((\alpha, 0), 0)\}$ を持たせます。これらは $E(\lambda)$ の異なる条件です。
2. *上限。* 条件は、$2^{\aleph_0} = \aleph_1$ セットの 1 つであるサポートとその部分によって決まります。 $\aleph_n$ のピースは、サイズ $\aleph_{n + 2}$ のセットの要素です。したがって、条件は最大でも $\aleph_1 \cdot \aleph_\omega^{\aleph_0}$ であり、GCH ではこれは $\aleph_{\omega + 1}$ になります。 *下限。* ここには不可算の通常の制限基数がないため、各サポートが許可されます。各機能については、$h$ と $h(n) < \omega_{n + 2}$ を $p_h(\aleph_n) = \{((h(n), 0), 0)\}$ にします。この$h$の番号は$\prod_n \aleph_{n + 2}$です。 @thm:cof-konig では、これは $\sum_n \aleph_{n + 1} = \aleph_\omega$ より大きくなります。
:::

::: solution exr:east-constant
1. すべての $n \in \omega$ を $E(\aleph_n) = \aleph_{\omega + 1}$ とします。関数は定数であり、$\aleph_{\omega + 1}$ は正規であり、各 $\aleph_n$ よりも大きくなります。つまり、これは Easton 関数であり、@thm:east-easton がモデルを与えます。基軸 $\aleph_{\omega + 1}$ は通常のものであり、ドメインにありません。そのパワーは最小の $\nu > \aleph_{\omega + 1}$ で、共終性は $\aleph_{\omega + 1}$ より大きくなります。 $\aleph_{\omega + 2}$です。
2. $2^{<\aleph_\omega} = \aleph_{\omega + 1} = 2^{\aleph_0}$。 @eq:east-singular-power により、$2^{\aleph_\omega} = (2^{\aleph_0})^{\aleph_0} = 2^{\aleph_0} = \aleph_{\omega + 1}$ が得られます。これにはモデルに関する情報は必要ありません。
:::

::: solution exr:east-strong-limit
$\kappa$ は、共ファイナリティ $\omega_1$ の制限基数です。単数の場合、@thm:east-silver は $2^\kappa = \kappa^+$ になります。これは単数です。通常の $\kappa$ は $\omega_1$ となり、これは強力な制限基数ではありません。 @thm:cof-power-cof によって、$\kappa^+ \le \kappa^{\aleph_1} \le \kappa^\kappa = 2^\kappa = \kappa^+$ になります。

$\operatorname{cf}(\kappa) > \omega$ 以降、$\omega$ から $\kappa$ までの関数は制限されています。つまり、$\kappa^{\aleph_0} \le \sum_{\alpha < \kappa} |\alpha|^{\aleph_0}$。各項は、無限 $\mu < \kappa$ に対して最大 $2^{\mu}$ であるため、$\kappa$ より小さくなります。したがって、合計は最大でも $\kappa$ になります。
:::

::: solution exr:east-konig-check
まずは$\operatorname{cf}(\aleph_\pi) > \aleph_\beta$。ステップ 2.1 では、値はステップ 1 を通過したテーブルの 1 つ、またはこのプロパティで選択された基数です。ステップ 2.2 では、このプロパティを持つ $\aleph_\sigma$、または $\sigma \ge \beta$ を持つ通常の基数 $\aleph_{\sigma + 1}$ です。

- *ステップ 3 の答え。* そうすると $\alpha \le \pi$ となり、答えは $\pi$ になります。 $\operatorname{cf}(\aleph_\pi) > \aleph_\beta = \operatorname{cf}(\aleph_\alpha)$ があるので、$\pi \ne \alpha$ になります。したがって、$\pi > \alpha$。
- *ステップ 4 の答え。* ここで、$\aleph_\beta = \operatorname{cf}(\aleph_\alpha)$ は $\operatorname{cf}(\aleph_\alpha)$ 未満ではありません。したがって、答えは$\alpha + 1$です。
:::

::: solution exr:east-gimel
1. 通常の$\kappa$には$\kappa^{\operatorname{cf}(\kappa)} = \kappa^\kappa = 2^\kappa$があります。
2. @eq:east-singular-power によって、$2^\kappa = \rho^{\operatorname{cf}(\kappa)}$ になります。最初のケースでは、$\mu < \kappa$ と $\mu \ge \operatorname{cf}(\kappa)$ および $2^\mu = \rho$ を組み合わせます。続いて$\rho^{\operatorname{cf}(\kappa)} = 2^\mu = \rho$。 2 番目のケースでは、$\rho$ は、長さ $\operatorname{cf}(\kappa)$ の cofinal シーケンスの値 $2^{\kappa_\alpha}$ の最高値であり、そのいずれでもありません。つまり、$\operatorname{cf}(\rho) = \operatorname{cf}(\kappa)$、および$2^\kappa = \rho^{\operatorname{cf}(\rho)}$です。

$\kappa$ の帰納法により、gimel 関数から $2^\kappa$ が得られます。$\kappa$ に到達すると、すべての $\mu < \kappa$ について $2^\mu$ がわかり、したがって、$\rho$ とケースがわかります。
:::

::: solution exr:east-count-lists
1. `examples/F9/easton` のプログラム `Allowed` はリストをテストし、`Lists(4, 6)` はすべての $6^4 = 1296$ リストを調べます。 90が見つかります。
2. 最後のインデックス $v$ を持つ $\aleph_0, \dots, \aleph_{n + 1}$ の適切なリストは、最後のインデックス $u \le v$ を持つ適切なリストから得られ、第 2 法則は $v > n + 1$ を要求します。つまり、$v > n + 1$ の場合は $a_{n + 1}(v) = \sum_{u \le v} a_n(u)$、そうでない場合は $a_{n + 1}(v) = 0$ になります。最初の行は$a_0(v) = 1$です。

| $v$ | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|
| $a_0(v)$ | 1 | 1 | 1 | 1 | 1 | 1 |
| $a_1(v)$ | 0 | 2 | 3 | 4 | 5 | 6 |
| $a_2(v)$ | 0 | 0 | 5 | 9 | 14 | 20 |
| $a_3(v)$ | 0 | 0 | 0 | 14 | 28 | 48 |

最後の行の合計は $14 + 28 + 48 = 90$ です。
:::

::: solution exr:east-inaccessible
1. $E$ にドメイン $\{\theta\}$ と値 $E(\theta) = \theta^{++}$ を持たせます。値は通常であり、$\theta$ より大きくなります。つまり、これはイーストン関数です。 @thm:east-easton では基数と共同ファイナリティが保持され、$M[G]$ では $2^\theta = \theta^{++}$ が保持されます。ポセットは $M$ で $\theta$-closed です。したがって、基数 $\mu < \theta$ には新しいサブセットはなく、$2^\mu = \mu^+$ は $M$ と同様に true です。したがって、GCH は $\theta$ で失敗し、それ以下では失敗します。枢機卿 $\theta$ は依然として通常であり、数えられず、強力な制限枢機卿であるため、アクセスできません。 $M[G]$ では $\mu < \theta$ にアクセスできないようにします。次に、$\mu$ は $M$ で正規であり、$\eta < \mu$ の $2^\eta < \mu$ は $M$ でも真です。したがって、$\mu$ は $M$ ではアクセスできなくなります。これは無理です、$\theta$が先です。
2. はい。基数と共同ファイナリティは保持されるため、$\theta$ は正規であり、$M[G]$ では数えられません。 $\mu < \theta$にしましょう。次に、$\mu \le \kappa < \theta$ を備えた通常の $\kappa$、および $2^\mu \le 2^\kappa = \kappa^{++} < \theta$ があります。したがって、$\theta$ は強力な制限基数です。 $E$の領域ではありません。定理のパート 3 により、すべての通常の $\kappa < \theta$ に対して、$2^\theta$ は $\operatorname{cf}(\nu) > \theta$ および $\nu \ge \kappa^{++}$ を伴う最小の $\nu > \theta$ になります。 $\theta^+$です。
:::

::: solution exr:east-class-countable
1. $\alpha > 0$ を $M$ の順序数とし、$g_\alpha(n) = \bigcup G(\alpha, n)$ とします。 $(\alpha, n)$ で定義されている条件は密です。したがって、$g_\alpha$ は $\omega$ から $\alpha$ への関数です。 $\gamma < \alpha$ の場合、一部の $n$ の $p$ と $p(\alpha, n) = \gamma$ の条件が密です。したがって、$g_\alpha$ は $\alpha$ 上にあります。 $(n, \gamma)$ の名前と条件 $\{((\alpha, n), \gamma)\}$ のすべてのペアのセットがその名前であるため、これは $M[G]$ にあります。名前の値のランクは最大でも名前のランクであるため、$M[G]$ の順序数は $M$ の順序数となります。
2. $\mathbb{P}_\beta$ をすべての $p \in \mathbb{P}$ と $\operatorname{dom}(p) \subseteq \beta \times \omega$ のセットとします。 $M$のセットです。 $D \in M$ を $\mathbb{P}_\beta$ に密にします。 $D$ に $\beta \times \omega$ への制限があるすべての $p \in \mathbb{P}$ のクラスは、$\mathbb{P}$ に密であり、定義可能です。したがって、$G$ はこれを満たし、$G_\beta$ は $D$ を満たします。したがって、$G_\beta$ は $M$ ではなく $\mathbb{P}_\beta$ の汎用であり、$M[G_\beta]$ は @thm:fnam-zfc による ZFC のモデルです。名称$\tau \in M$がセットとなります。したがって、その中のすべての条件とその中の名前は 1 つの $\mathbb{P}_\beta$ にあり、$\tau$ の値は $M[G_\beta]$ にあります。ということで$M[G] = \bigcup_\beta M[G_\beta]$。
3. $X \in M[G]$ が、$M[G]$ にある $\omega$ のすべてのサブセットのセットであるとします。次に、$\beta$ の場合は $X \in M[G_\beta]$ です。このモデルは推移的であるため、$X$ のすべての要素は $M[G_\beta]$ にあります。 $\delta$ を $M[G_\beta]$ の最初の不可算順序数とします。パート 1 には、$\omega$ から $M[G]$ の $\delta$ への関数 $g_\delta$ があります。 $R$ を、$(m, n)$ と $g_\delta(m) < g_\delta(n)$ のすべてのペアのセットとします。 $M$ における $\omega \times \omega$ と $\omega$ の全単射によって、$R$ を $\omega$ のサブセットとしてコード化します。コードは $M[G]$ であるため、$X$ および $R \in M[G_\beta]$ になります。 $M[G_\beta]$ では、関係 $R$ により、$\omega$ から順序数へのマップが得られます。 $R$ に $(m, n)$ も $(n, m)$ も存在しない場合は、$m$ と $n$ を識別し、その前の注文タイプに $n$ を送信します。これは$g_\delta$のマップです。したがって、$\delta$ は $M[G_\beta]$ で数えられますが、矛盾しています。
:::

::: solution exr:east-silver-two
$\kappa = \aleph_{\omega_1}$、$\theta = \omega_1$、$\kappa_\alpha = \aleph_\alpha$とします。シーケンスは連続しており、すべての $\mu < \kappa$ に対して $2^\mu < \kappa$ です。

*補題。* $F$ を、$f$ と $f(\alpha) \in A_\alpha$ を含むほぼ互いに素な関数群とし、$S = \{\alpha < \theta : |A_\alpha| \le \kappa_\alpha^{++}\}$ を固定とする。続いて$|F| \le \kappa^{++}$。

*証明* $\alpha \in S$ は $A_\alpha \subseteq \kappa_\alpha^{++}$ と仮定できます。 @lem:east-next-values の証明のように $F_{f, T}$ と $F_f$ を定義します。 $\alpha \in T$ の場合、値 $g(\alpha) \le f(\alpha)$ と $g \in F_{f, T}$ は、最大 $\kappa_\alpha^+$ のサイズのセット内にあります。したがって、補題は $|F_{f, T}| \le \kappa^+$ と $|F_f| \le 2^\theta \cdot \kappa^+ = \kappa^+$ を与えます。 $|F| > \kappa^{++}$ と仮定し、$F' \subseteq F$ のサイズを $\kappa^{++}$ とします。すると、$\bigcup_{f \in F'} F_f$のサイズはせいぜい$\kappa^{++}$で、その外に$g \in F$があります。各 $f \in F'$ のセット $\{\alpha \in S : g(\alpha) \le f(\alpha)\}$ は固定ではありません。つまり、固定セットでは $f(\alpha) < g(\alpha)$、そして $f \in F_g$ になります。したがって、$\kappa^{++} = |F'| \le |F_g| \le \kappa^+$、矛盾します。

*結果* $X \subseteq \kappa$ の関数 $f_X(\alpha) = X \cap \kappa_\alpha$ はほぼ素です。 $\alpha$ での値は $\mathcal{P}(\kappa_\alpha)$ にあり、サイズは $\aleph_{\alpha + 2} = \kappa_\alpha^{++}$ です。つまり$2^\kappa \le \kappa^{++} = \aleph_{\omega_1 + 2}$。
:::

::: solution exr:east-increasing
1. $B = \bigcup_n B_n$ を $B_0 \subseteq B_1 \subseteq \dots$ および $|B_n| \le \aleph_n$ と書きます。 $g(0) = 0$ とし、$n \ge 1$ の場合、$g(n)$ をすべての $f \in B_{n - 1}$ に対する $f(n) + 1$ の最高値とします。これらは、最大でも通常の基数 $\omega_n$ より下の $\aleph_{n - 1}$ 順序数であるため、$g(n) < \omega_n$ になります。 $f \in B_m$ の場合、すべての $n > m$ は $f \in B_{n - 1}$ になります。したがって、すべての $n > m$ は $f(n) < g(n)$ になります。
2. $\xi$ では再帰を使用します。すべての $\eta < \xi$ に対して $f_\eta$ を与えます。ここで、$\xi < \omega_{\omega + 1}$ です。セット $B = \{f_\eta : \eta < \xi\}$ には最大でも $\aleph_\omega$ 要素があります。パート 1 では、すべての $\eta < \xi$ に対して $f_\eta <^* f_\xi$ を含む関数 $f_\xi$ を提供します。
3. $|\Pi| \le \aleph_\omega^{\aleph_0} \le 2^{\aleph_\omega} = \aleph_{\omega + 1}$。 $(h_\xi)_{\xi < \omega_{\omega + 1}}$ を $\Pi$ のすべての要素のリストとし、必要に応じて繰り返します。パート 2 では、$B = \{f_\eta : \eta < \xi\} \cup \{h_\xi\}$ を取り上げます。次に、$\xi$ ごとに $h_\xi <^* f_\xi$ になります。
4. シェラの配列を$(f_\xi)$とし、$|C| \le \aleph_\omega$とする。 $h \in C$ ごとに、$\xi(h)$ と $h <^* f_{\xi(h)}$ を選択します。基本的な $\aleph_{\omega + 1}$ は通常であるため、すべての $h \in C$ に対して $\xi(h) \le \xi$ を含む $\xi < \omega_{\omega + 1}$ が存在します。 $C$ を選択すると、$f_\xi <^* h$ を備えた $h \in C$ があります。次に $f_\xi <^* h <^* f_{\xi(h)}$、$f_{\xi(h)}$ は $f_\xi$ または $<^* f_\xi$ になります。つまり$f_\xi <^* f_\xi$ですが、これは不可能です。 Shelah [@shelah1994] の本は、シーケンスの存在を証明しており、そのような製品についてはさらに多くのことが証明されています。
:::

::: solution exr:east-lean
```lean
import Mathlib.SetTheory.Cardinal.Cofinality.Ordinal

open Cardinal Ordinal

theorem law_of_order {κ μ : Cardinal} (h : κ ≤ μ) :
    (2 : Cardinal) ^ κ ≤ 2 ^ μ :=
  power_le_power_left two_ne_zero h

theorem law_of_cofinality {κ : Cardinal} (h : ℵ₀ ≤ κ) :
    κ < ((2 : Cardinal) ^ κ).ord.cof :=
  lt_cof_ord_power h one_lt_two

example : (2 : Cardinal) ^ ℵ₀ ≠ ℵ_ ω := by
  intro h
  have h1 := law_of_cofinality le_rfl
  rw [h, ord_aleph, cof_omega isSuccLimit_omega0, cof_omega0] at h1
  exact lt_irrefl _ h1
```

Mathlib では、すべての基数の型は `Cardinal` です。そのコファイナリティ関数 `cof` は順序数を取るため、`.ord.cof` と書きます。ここで、`ord` はサイズ $2^\kappa$ の最初の順序数を示します。順序の法則は Mathlib の補題の 1 つであり、共終性の法則も同様です。 2 番目の条件は、$\kappa$ が無限大であることです。最後のクレームについては、$2^{\aleph_0} = \aleph_\omega$ を想定します。次に、`h1` は $\aleph_0 < \operatorname{cf}(2^{\aleph_0})$ と言い、右側を書き換えます。`ord_aleph` は $\omega_\omega$ の共ファイナリティに、`cof_omega` は $\omega$ の共ファイナリティに、`cof_omega0` は $\aleph_0$ に変わります。したがって、`h1` は $\aleph_0 < \aleph_0$ になります。
:::
