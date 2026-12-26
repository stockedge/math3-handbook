---
title: 正確な値
---

$M$ で CH を true とし、$\aleph_2$ 行を追加します。最後のセクションまでに、$M[G]$ の連続体は少なくとも $\aleph_2$ になります。 $\aleph_5$でもいいですか？新しい実数は行だけではありません。2 つの行からそれらの合計を作成でき、すべての行からさらに多くの実数を作成できます。したがって、$M[G]$ の実数をすべて上から数えます。 $M$ ではそれらを数えることができませんが、それらの *名前* を数えることができます。

## 名前を数える

セクション 5.7 で、$\omega$ のサブセットの適切な名前が、$n \in \omega$ ごとに 1 つのアンチチェーン $C_n$ によって与えられることを思い出してください。 $M[G]$ の $\omega$ の各サブセットは、$M$ (@prop:fnam-nice-names) のナイスネームの値です。ここで ccc が再び役に立ちます。アンチチェーンは *数えられる* 一連の条件であるため、その数はそれほど多くありません。

::: theorem thm:cnch-continuum (連続体の価値)
$\kappa$ を、$\kappa^{\aleph_0} = \kappa$ が $M$ で真となるような $M$ の無限基数とする。 $G$ を $M$ ではなく $\operatorname{Fn}(\kappa \times \omega, 2)$ で汎用にします。次に、$M[G]$ は $M$ と同じ基数を持ち、
$$ 2^{\aleph_0} = \kappa \quad \text{is true in } M[G] . $$
:::

::: proof
@thm:cnch-not-ch では基数は同じであり、$M[G]$ では $2^{\aleph_0} \ge \kappa$ になります。 $2^{\aleph_0} \le \kappa$ を $M[G]$ で証明します。

$M$で数えます。条件は、$\kappa \times \omega \times 2$ の有限サブセット、サイズ $\kappa$ のセットです。サイズ $\kappa$ の無限セットには、@thm:crd-hessenberg と和集合境界による $\kappa$ 有限サブセットがあります。つまり$|\mathbb{P}| = \kappa$。各アンチチェーンは、$\mathbb{P}$ から @prop:cnch-ccc までの可算サブセットです。空ではない可算サブセットは関数 $\omega \to \mathbb{P}$ の範囲であるため、アンチチェーンは最大で $\kappa^{\aleph_0} = \kappa$ になります。 $\omega$ のサブセットの素敵な名前は、アンチチェーンのシーケンス $(C_n)_{n \in \omega}$ です。したがって、素敵な名前はせいぜい $\kappa^{\aleph_0} = \kappa$ です。 $(\nu_\xi : \xi < \kappa)$ を $M$ 内のすべてのリストにします。

このリストと $G$ は $M[G]$ にあるため、マップ $\xi \mapsto (\nu_\xi)_G$ は $M[G]$ にあります。 @prop:fnam-nice-names により、$M[G]$ 内の $\omega$ の各サブセットはその値の 1 つになります。したがって、$M[G]$ には、$\kappa$ から $\mathcal{P}(\omega)$、および $2^{\aleph_0} \le \kappa$ へのマップがあります。
:::

証明には 2 つの側面があります。行には $\kappa$ の実数が与えられますが、名前には $\kappa^{\aleph_0}$ しか許可されません。仮説 $\kappa^{\aleph_0} = \kappa$ は 2 つの辺を等しくします。これを無視することはできません。$(2^{\aleph_0})^{\aleph_0} = 2^{\aleph_0}$ は ZFC の定理です。したがって、$M[G]$ に $2^{\aleph_0} = \kappa$ がある場合は、そこに $\kappa^{\aleph_0} = \kappa$ が表示されます。 $M$ の $\omega$ から $\kappa$ までの関数は $M[G]$ の関数の中にあり、基数は同じです。したがって、$\kappa^{\aleph_0} = \kappa$ は $M$ にも当てはまります。

## $\aleph_{17}$に登る

$M$ で $\kappa^{\aleph_0} = \kappa$ を満たす枢機卿はどれですか? $M$ で CH が true の場合、最初のものが true になります。

::: example ex:cnch-seventeen ($\aleph_{17}$ の $\aleph_0$ 乗)
私たちは $M$ で作業しており、CH とします。それから
$$ \aleph_1^{\aleph_0} = (2^{\aleph_0})^{\aleph_0} = 2^{\aleph_0} = \aleph_1 . $$
ハウスドルフの公式 (@thm:cof-hausdorff) と $\beta = 0$ では、$\aleph_{n + 1}^{\aleph_0} = \aleph_{n + 1} \cdot \aleph_n^{\aleph_0}$ となります。したがって、登ることができます。
$$ \aleph_2^{\aleph_0} = \aleph_2 \cdot \aleph_1^{\aleph_0} = \aleph_2 \cdot \aleph_1 = \aleph_2, \qquad \aleph_3^{\aleph_0} = \aleph_3 \cdot \aleph_2^{\aleph_0} = \aleph_3 \cdot \aleph_2 = \aleph_3 . $$
$\aleph_1$ から $16$ ステップを実行すると、$\aleph_{17}^{\aleph_0} = \aleph_{17}$ が得られます。したがって、$\operatorname{Fn}(\omega_{17}^M \times \omega, 2)$ は、$M[G]$ で $2^{\aleph_0} = \aleph_{17}$ を true にします。

これらの数字を使ってもう一度数えてみましょう。 $\aleph_{17}$ 条件があり、各アンチチェーンは数えられます。したがって、アンチチェーンは最大でも $\aleph_{17}^{\aleph_0} = \aleph_{17}$ 個、アンチチェーンの配列は最大でも $\aleph_{17}^{\aleph_0} = \aleph_{17}$ 個存在します。
:::

$M$ で GCH が true の場合、@prop:cof-gch-powers のパート 3 は、数えられない共終性を持つ無限基数 $\kappa$ ごとに $\kappa^{\aleph_0} = \kappa$ という質問に答えます。

::: corollary cor:cnch-values (多くの値)
ZF が一貫していると仮定します。

1. 各自然数 $n \ge 1$ について、理論 ZFC と $2^{\aleph_0} = \aleph_n$ は一致します。
2. ZFC と $2^{\aleph_0} = \aleph_{\omega + 1}$ は一貫しています。
:::

::: proof
@thm:gchl-consistency により、ZFC と GCH の一貫性が保たれます。証明後の本文のように、GCH を使用した基本理論 ZFC には @thm:fnam-consistency の形式を使用します。したがって、$M$ を、十分な長さの GCH を備えた ZFC の公理の有限リストの可算推移モデルとする。 $\kappa$ を $\omega_n^M$ または $\omega_{\omega + 1}^M$ とします。 $M$の後継枢機卿なので$M$でレギュラーなので$\operatorname{cf} \kappa > \omega$。 $n = 1$ の場合、これは $\kappa = \omega_1^M$ の場合です。つまり、$M$ では $\kappa^{\aleph_0} = \kappa$、$M[G]$ では $2^{\aleph_0} = \kappa$ となります。枢機卿のリストにおける $\kappa$ の位置は、@thm:cnch-ccc-cardinals による $M[G]$ でも同じです。
:::

## 決して起こらない値

@fig:cnch-valuesを見てください。 $\aleph_n$ と $\aleph_{\omega + 1}$ の間に $\aleph_\omega$ がありますが、リストにはありません。強制法することはできません。ZFC は $2^{\aleph_0} \ne \aleph_\omega$ (@cor:cof-continuum-not-aleph-omega) を証明します。その理由はケーニッヒの定理でした。$2^{\aleph_0}$ の共終性は不可算 (@cor:cof-cof-power) であり、$\aleph_\omega$ は $\aleph_n$ の可算集合の上限です。

::: figure fig:cnch-values {fig=f9-cnch-values width=0.95}
$\aleph_{\omega + 1}$ までの無限基数。フルディスクは、連続体が何らかの拡張で持つ値をマークします。値 $\aleph_0$ と $\aleph_\omega$ は不可能です。1 つ目はカントールの定理によるもので、2 つ目はケーニッヒの定理によるものです。
:::

$\aleph_\omega$ 行を使用するとどうなりますか?誰も私たちを止めません、そして、ポセットはcccを持っています。

::: example ex:cnch-aleph-omega ($\aleph_\omega$ 行)
$M$ で GCH を true とし、$\kappa = \omega_\omega^M$ とします。 $M[G]$には、@thm:cnch-not-chによる$2^{\aleph_0} \ge \aleph_\omega$があります。 $2^{\aleph_0} \ne \aleph_\omega$以降、$2^{\aleph_0} \ge \aleph_{\omega + 1}$でも。他の方向については、以前と同様に名前を数えます。 $M$ には $\aleph_\omega$ の条件があり、最大でも $\aleph_\omega^{\aleph_0}$ の素敵な名前があります。 @prop:cof-gch-powers のパート 2 では、$\operatorname{cf} \aleph_\omega = \omega$ 以降、この番号は $M$ の $\aleph_{\omega + 1}$ になります。したがって、$2^{\aleph_0} = \aleph_{\omega + 1}$ は $M[G]$ で true になります。

$\aleph_\omega$ 実数を入力すると、$\aleph_{\omega + 1}$ が出力されます。追加の実数は名前によって作成されます。適切な名前は数えられるほど多くの条件を選択し、$\aleph_\omega$ を超える数えられる条件のセットが存在します。
:::

$\aleph_{\omega + 1}$ 行の場合、値も $\aleph_{\omega + 1}$ になります。したがって、異なるポーズでも同じ連続体が得られます。

コーエンの定理は次の形式で完成しました: *GCH から開始して十分な行を追加した場合、連続体はケーニッヒの定理が許可する各基数にすることができます*。より正確には、GCH が $M$ で true で、$\kappa$ が $\operatorname{cf} \kappa > \omega$ を含む $M$ の基数である場合、$2^{\aleph_0} = \kappa$ は $M[G]$ で true になります。ソロベイ氏は短いメモのタイトルで全体的な結果を述べた：連続体は「あるべきものであれば何でもあり得る」[@solovay1965]。第 8 章では、$2^{\aleph_1}$、$2^{\aleph_2}$、および他のすべての通常の枢機卿に対して一度に同じことを尋ねます。

::: pitfall
定理は $M$ でカウントされ、$M[G]$ について話します。 $\kappa$ 行を追加しても、必ずしも $2^{\aleph_0} = \kappa$ が得られるわけではありません。 $M$ に $2^{\aleph_0} = \aleph_5$ があり、$\aleph_2$ 行を追加すると、$M[G]$ の連続体は少なくとも $\aleph_5$ になります。つまり、$M$ の実数はまだ存在し、基数は同じです。
:::

::: check chk:cnch-value
1. $2^{\aleph_0} = \aleph_5$を$M$にします。 $2^{\aleph_0} = \aleph_9$ が得られる行数はどれですか。また、この数の $M$ が $\kappa^{\aleph_0} = \kappa$ になるのはなぜですか?
2. $M$ で CH を true とします。 1 行、つまり $\operatorname{Fn}(1 \times \omega, 2)$ には、$\omega$ のサブセットの適切な名前がいくつありますか?拡張子の$2^{\aleph_0}$とは何ですか？
3. 基数 $\aleph_{\omega + \omega}$、$\aleph_{\omega_1}$、$\aleph_{\omega_1 + \omega}$、$\aleph_{\omega_1 + 1}$ のどれが連続体の値になり得ますか?
4. アンチチェーンが可算であるという @thm:cnch-continuum の証明はどこで使用されますか?これがなければカウントは何を示すでしょうか?
:::
