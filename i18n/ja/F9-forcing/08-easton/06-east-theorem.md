---
title: イーストンの定理
---

GCH のモデルをイーストン製品で強制法します。通常の $\lambda$ ごとに、それを 2 つの部分に分割し、Easton の補題を適用します。まず、最後の 2 つのセクションが何を意味するかを書き留めます。

::: corollary cor:east-low (λ 上の関数は下部から来ます)
$M$ で GCH を true にし、$E \in M$ を $M$ の Easton 関数とし、$G$ を $M$ ではなく $\mathbb{P} = \mathbb{P}_E^M$ で汎用とします。 $\lambda$ を $M$ の無限正則基数とし、$G^{\le \lambda} = G \cap \mathbb{P}^{\le \lambda}$ とします。次に、$M[G]$ にある $\lambda$ から順序数までの各関数は、$M[G^{\le \lambda}]$ にあります。
:::

::: proof
@lem:east-split のパート 1 により、$G$ を $G^{\le \lambda} \times G^{> \lambda}$ と書くことができます。このフィルターは、$M$ ではなく $\mathbb{P}^{\le \lambda} \times \mathbb{P}^{> \lambda}$ で汎用です。パート 2 と 3 により、2 つの要素は @lem:east-easton の仮説を満たします。その補題のパート 2 はクレームです。
:::

この定理はセクション 8.1 の質問に答えます。また、$E$ が何も言わない通常の基数での値も提供します。

::: theorem thm:east-easton (イーストン)
$M$ で GCH を true にし、$E \in M$ を $M$ の Easton 関数とし、$G$ を $M$ ではなく $\mathbb{P} = \mathbb{P}_E^M$ で汎用とします。

1. $M$ と $M[G]$ は同じ基数と同じ共ファイナリティを持ちます。
2. 各 $\kappa \in \operatorname{dom}(E)$ には、$M[G]$ に $2^\kappa = E(\kappa)$ があります。
3. $\kappa$ を、$\operatorname{dom}(E)$ にはない無限の通常の基数とする。次に、$M[G]$ の $2^\kappa$ は、$\mu < \kappa$ を含むすべての $\mu \in \operatorname{dom}(E)$ に対して、$\operatorname{cf}(\nu) > \kappa$ および $\nu \ge E(\mu)$ を含む最小の基数 $\nu > \kappa$ です。
:::

**イーストンの定理** という名前は、この定理に使用され、次のセクションで基数のクラスを使用したその形式にも使用されます。

::: proof
*パート 1.* $M$ のそれぞれの不可算正則基数 $\delta$ が $M[G]$ で正則であることを示すだけで十分です。その後、$M$ の後継基数はすべて保存され、基数の制限は基数になります。 $\operatorname{cf}^M(\gamma) = \delta$ の場合、$\gamma$ は $M[G]$ 内で $\delta$ と同じ共終性を持ち、これは $\delta$ になります。

$\delta$ が $M[G]$ で正規ではないとして、$\lambda = \operatorname{cf}^{M[G]}(\delta) < \delta$ とします。この場合、$\lambda$ は $M[G]$ の無限正基数であり、したがってより小さいモデル $M$ でも同様です。 $f : \lambda \to \delta$ を無制限の範囲を持つ $M[G]$ の関数とします。 @cor:east-low によって、$f \in M[G^{\le \lambda}]$ になります。 @lem:east-split により、ポセット $\mathbb{P}^{\le \lambda}$ は $M$ に $\lambda^+$ チェーン条件を持ちます。基幹 $\delta$ は、$M$、$\delta \ge \lambda^+$ のレギュラーです。つまり、$\delta$ は、@thm:pcar-cc による $M[G^{\le \lambda}]$ の正規です。これは $f$ と矛盾します。

*パート 2 と 3。* $\kappa$ を無限の通常の基数とします。 $M$ では、$\nu$ を最小基数とします。
$$ \nu > \kappa, \qquad \operatorname{cf}(\nu) > \kappa, \qquad \nu \ge E(\mu) \text{ for all } \mu \in \operatorname{dom}(E) \text{ with } \mu \le \kappa . $$ {#eq:east-next}
十分に大きな枢機卿の後継者は 1 人であるため、そのような枢機卿が存在します。 $\kappa \in \operatorname{dom}(E)$ の場合、$\nu = E(\kappa)$: 基本 $E(\kappa)$ には 3 つのプロパティがあり、3 番目のプロパティは $\nu \ge E(\kappa)$ を与えます。 $\kappa \notin \operatorname{dom}(E)$ の場合、$\nu$ はパート 3 の基数です。したがって、$M[G]$ で $2^\kappa = \nu$ を表示する必要があります。パート 1 では、$\nu$ のプロパティは $M$ と $M[G]$ で同じことを意味します。

*上限。* @cor:east-low により、$M[G]$ 内の $\kappa$ のすべてのサブセットが $M[G^{\le \kappa}]$ になります。私たちはそこでそれらを数えます。 $\operatorname{dom}(E)$ に要素 $\mu \le \kappa$ がない場合、下の部分は自明であり、$M[G^{\le \kappa}] = M$ になります。この場合は$\nu = \kappa^+$、これは$M$の$2^\kappa$です。

もう 1 つのケースでは、$M$ で作業し、$\mathbb{P}^{\le \kappa}$ の条件をカウントします。 @lem:east-split の証明と同様に、条件 $p$ は $\kappa$ より小さいサイズの関数 $\hat p$ を与えます。そのドメインは、$\mu \in \operatorname{dom}(E)$、$\mu \le \kappa$、$\alpha < E(\mu)$、および $\xi < \mu$ を含むトリプル $(\mu, \alpha, \xi)$ のセット $I$ の一部です。すべての $E(\mu)$ は最大でも $\nu$ であるため、$|I| \le \nu$ になります。 @prop:cof-gch-powers と $\operatorname{cf}(\nu) > \kappa$ により、$\nu^\kappa = \nu$ になります。したがって、最大でも $\nu$ 関数 $\hat p$ があります。条件 $p$ は、$\hat p$ および $\operatorname{dom}(p)$ によって決定され、最大で $2^\kappa = \kappa^+ \le \nu$ ドメインが存在します。したがって、$|\mathbb{P}^{\le \kappa}| \le \nu$。このポセットには $\kappa^+$ チェーン条件があります。 @prop:pcar-power-boundにより、$M[G^{\le \kappa}]$は$2^\kappa \le |\nu^\kappa| = \nu$を満たします。したがって、$M[G]$ でも同じことが当てはまります。

*下限* $\mu \in \operatorname{dom}(E)$ を $\mu \le \kappa$ とします。 $g_\mu$ を、すべての $p(\mu)$ と $p \in G$ および $\mu \in \operatorname{dom}(p)$ の和集合とします。 $\alpha < \beta < E(\mu)$にしましょう。ピース $p(\mu)$ の要素は $\mu$ よりも少ないため、$(\alpha, \xi)$ の値 0 と $(\beta, \xi)$ の値 1 によって新しい場所 $\xi < \mu$ で拡張できます。したがって、行 $\alpha$ と $\beta$ を異なるものにする条件は密であり、$g_\mu$ には $E(\mu)$ の異なる行があります。同様に、$g_\mu$ はすべての $E(\mu) \times \mu$ で定義されます。パート 1 では、順序数 $E(\mu)$ は $M[G]$ の基数です。つまり、$M[G]$の$2^\kappa \ge 2^\mu \ge E(\mu)$。カントールの定理と共終則により、$2^\kappa$ は @eq:east-next の 3 つの特性をすべて備えています。したがって、$2^\kappa \ge \nu$。
:::

パート 1 には、単数形の枢機卿の後継者が含まれていることに注意してください。たとえば、$\aleph_\omega$ には下部がありませんが、$\aleph_{\omega + 1}$ は保存されます。その共終点が $\aleph_n$ になった場合、$\aleph_n$ でのカットにより矛盾が生じます。

::: example ex:east-lists-true (セクション 8.1 のリスト)
$M$ を GCH のモデルとする。

- リスト $(3, 5, 5, 7)$。定理により、$2^{\aleph_0} = \aleph_3$、$2^{\aleph_1} = 2^{\aleph_2} = \aleph_5$、$2^{\aleph_3} = \aleph_7$ が得られます。パート 3 までに、$n = 4, 5, 6$ の $2^{\aleph_n} = \aleph_7$ と $n \ge 7$ の $2^{\aleph_n} = \aleph_{n + 1}$ も取得します。
- セクション 8.3 の 2 つの値。 $E(\aleph_0) = \aleph_3$ および $E(\aleph_1) = \aleph_5$ の場合、$\aleph_0, \dots, \aleph_5$ の累乗は $\aleph_3, \aleph_5, \aleph_5, \aleph_5, \aleph_5, \aleph_6$ です。これは@prop:east-orderと一致します。
- リスト $(\omega_1, \omega_1 + 1, \omega_1 + 1, \omega_1 + 1)$。少ない量から始めることもできます。 $E$ にドメイン $\{\aleph_0\}$ と値 $E(\aleph_0) = \aleph_{\omega_1}$ を持たせます。パート 3 により、値 $2^{\aleph_1}$ は $\operatorname{cf}(\nu) > \aleph_1$ を伴う最小の $\nu \ge \aleph_{\omega_1}$ になります。 $\aleph_{\omega_1 + 1}$です。
:::

## GCH が最初に失敗するのはどこですか?

::: example ex:east-first-failure (4モデルで初のGCH障害発生)
これらの各モデルで、$2^\kappa \ne \kappa^+$ を持つ最小無限基数 $\kappa$ を探します。 GCH のモデルを強制法的にオーバーします。

|イーストン関数 | GCH の最初の失敗 |
|---|---|
| $E(\aleph_0) = \aleph_3$、$E(\aleph_1) = \aleph_5$ | |
| $E(\aleph_3) = \aleph_5$ | $\aleph_3$ |
| $E(\aleph_{\omega + 1}) = \aleph_{\omega + 3}$ | $\aleph_{\omega + 1}$ |
| $E(\aleph_1) = \aleph_2$、$E(\aleph_2) = \aleph_{\omega_1 + 1}$ | |

3 行目の権限 $2^{\aleph_n} = \aleph_{n + 1}$ と $2^{\aleph_\omega} = \aleph_{\omega + 1}$ も GCH と同様です。ポセットには 1 つの座標があり、$\aleph_{\omega + 1}$ で閉じられています。したがって、@thm:pcar-closed までに、$\aleph_\omega$ までの基数は新しいサブセットを取得しません。
:::

最初の失敗は単一の枢機卿である可能性がありますか? Easton のモデルでは、GCH が $\kappa$ 以下に保持されている場合、@prop:east-singular は特異値 $\kappa$ で $2^\kappa = \kappa^+$ を与えるため、それはできません。他のモデルの場合、質問はさらに難しくなります。セクション 8.8 で戻ります。

## 一貫性に関する定理

@thm:east-easton は可算推移モデルから始まります。第 6 章と同様に、ZFC が一貫していることだけを前提としたステートメントが必要です。次に、$E$ は数式で与えられる必要があります。式では、異なるモデルの異なるセットを定義できます。強制法しても $\mathbf{L}$ は変わらないので、$\mathbf{L}$ で読み込みます。

::: corollary cor:east-consistency (一貫性のあるフォーム)
$\varepsilon(x, y)$ を、ZFC と $\mathbf{V} = \mathbf{L}$ が「$(x, y)$ と $\varepsilon(x, y)$ のペアがセットを形成し、このセットがイーストン関数である」ことを証明するような式とします。 ZFC が一貫している場合、ZFC は次の 2 つの文とも一貫しています。

- $\mathbf{L}$ と $\mathbf{V}$ は同じ基数を持ちます。
- $\mathbf{L}$ で $\varepsilon(\kappa, \nu)$ が true の場合は、$2^\kappa = \nu$。
:::

::: proof
証明後の本文のように、$\mathbf{V} = \mathbf{L}$ を使用した基本理論 ZFC には @thm:fnam-consistency の形式を使用します。 ZFC が @thm:gchl-consistency である場合、この理論は一貫しており、GCH であることが証明されます。 $M$ を、この理論の十分に長い有限部分の可算推移モデルとする。式 $\varepsilon$ は、$M$ のイーストン関数 $E \in M$ を定義します。 $G$ を $M$ ではなく $\mathbb{P}_E^M$ でジェネリックにします。

モデル $M$ と $M[G]$ は同じ順序数を持ちます。したがって、それらは同じ構成可能なセット (@prop:cstr-l-absolute) を持ち、$M[G]$ という意味での $\mathbf{L}$ は $M$ になります。 @thm:east-easton により、モデル $M[G]$ は $M$ と同じ基数を持ち、$\kappa \in \operatorname{dom}(E)$ については $2^\kappa = E(\kappa)$ が当てはまります。したがって、$M[G]$ では両方の文が true になります。
:::

$\varepsilon$ が $(3, 5, 5, 7)$ などのインデックスのリストについて話している場合、結果では $\mathbf{L}$ を忘れることができます。 2 つのモデルの基数は同じであるため、$\aleph_n$ は両方で同じ基数です。したがって、ZFC が一貫している場合、$2^{\aleph_0} = \aleph_3$、$2^{\aleph_1} = 2^{\aleph_2} = \aleph_5$、および $2^{\aleph_3} = \aleph_7$ も一貫しています。 2 つの法則を満たす 4 つの自然数の各リスト、およびすべての $n \in \omega$ に対する $2^{\aleph_n} = \aleph_{n + 2}$ などの規則にも同じことが当てはまります。

したがって、ZFC が一貫している場合、ZFC が $\aleph_0$ から $\aleph_3$ に対して証明する有限インデックスに対する唯一の制限は 2 つの法則です。これがF3巻の@rem:cof-eastonが正規枢機卿一式と約束した証だ。この発言は、すべての正規枢機卿について一度に述べており、次のセクションでも同様です。

::: check chk:east-theorem
1. $E(\aleph_0) = \aleph_2$ と $E(\aleph_2) = \aleph_{\omega_3}$ とします。 $M[G]$ で $2^{\aleph_1}$、$2^{\aleph_3}$、および $2^{\aleph_4}$ を検索します。
2. $E$ の値が減少しないことを証明のどの部分で使用していますか?
3. $\mathbb{P}_E$ は、いくつかの基軸 $\theta$ の $\theta$ チェーン条件を持つポセットですか?ポセットのサイズから探してください。
4. $E(\aleph_{\omega + 1}) = \aleph_{\omega + 3}$ を唯一の値とします。なぜすべての $2^{\aleph_n}$ は $M$ と同じなのでしょうか?
:::
