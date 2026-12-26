---
title: 選択肢のないモデル
---

自然数ごとに 1 行ずつ、$a_0, a_1, a_2, \dots$ 行が含まれるテーブルを考えます。行 $0$ が $1$ で始まり、行 $1$ が $0$ で始まり、他には何も分からないとします。次に、2 つの行の番号 $0$ と $1$ を交換します。新しいテーブルは、$M$ の古いテーブルと同じくらい優れています。行の *セット* はまったく変更されていません。しかし、*リスト* $0 \mapsto a_0,\ 1 \mapsto a_1, \dots$ は変更されました。したがって、そのような交換では見ることができないものだけを受け入れる人は、行のセットを知っていますが、そのリストを知りません。このセクションでは、このアイデアを ZF のモデル $N$ に変換します。 $N$ では、選択公理は false です。

このセクションは前のセクションよりも難しいです。最初の読み取りでは、校正なしで @thm:cnch-symmetric-zf を取得し、@thm:cnch-no-choice の校正を読みます。

## 自己同型は名前を移動します

セクション 4.8 で、ポーズセットの自己同型は順序と $\mathbb{1}$ を保つ全単射であることを思い出してください。 $\pi \in M$ を $\mathbb{P} \in M$ の自己同型とする。すべての条件、すべてのレベルに適用すると、名前が移動します。
$$ \pi \tau = \{(\pi \sigma, \pi(p)) : (\sigma, p) \in \tau\} . $$ {#eq:cnch-action}
これは再帰による定義であり、その逆の $\tau \mapsto \pi^{-1} \tau$ を使用して、それ自体に $M^{\mathbb{P}}$ のマップを与えます。 $\pi(\mathbb{1}) = \mathbb{1}$ なので、$x \in M$ ごとに $\pi \check{x} = \check{x}$ があります。

::: lemma lem:cnch-symmetry (対称補題)
$\pi \in M$ を $\mathbb{P}$ の自己同型とし、$G$ を $M$ 上の $\mathbb{P}$ の総称とします。

1. $\pi[G]$ は、$\tau \in M^{\mathbb{P}}$ の各名前に対して $M$ および $(\pi \tau)_{\pi[G]} = \tau_G$ よりも汎用的です。ということで$M[\pi[G]] = M[G]$。
2. $\varphi(\bar{x})$ を式、$\bar{\tau}$ を $M^{\mathbb{P}}$ の名前とします。次に、$\pi(p) \Vdash \varphi(\pi \bar{\tau})$ の場合に限り、$p \Vdash \varphi(\bar{\tau})$ になります。
:::

::: proof
*パート 1.* $M$ の自己同型は、$M$ の密集合を $M$ の密集合に送信するため、$\pi[G]$ はジェネリックです (セクション 4.8)。 $\tau$ レベルの帰納法により、
$$ (\pi \tau)_{\pi[G]} = \{(\pi \sigma)_{\pi[G]} : (\sigma, p) \in \tau,\ \pi(p) \in \pi[G]\} = \{\sigma_G : (\sigma, p) \in \tau,\ p \in G\} = \tau_G . $$

*パート 2.* $p \Vdash \varphi(\bar{\tau})$ とし、$H$ を $\pi(p) \in H$ と総称します。次に、$G = \pi^{-1}[H]$ は汎用であり、$p \in G$ です。したがって、$\varphi(\bar{\tau}_G)$ は $M[G]$ で true になります。パート 1 には、$M[H] = M[G]$ と $(\pi \bar{\tau})_H = \bar{\tau}_G$ があります。したがって、$\varphi((\pi \bar{\tau})_H)$ は $M[H]$ で true になります。逆の場合は $\pi^{-1}$ を使用します。
:::

セクション 4.8 のコインの交換は、今や真実についての記述です。$p$ が名前 $\bar{\tau}$ について何かを言うなら、$\pi(p)$ は移動された名前について同じことを言います。

## 数字のない行

ここからは $\mathbb{P} = \operatorname{Fn}(\omega \times \omega, 2)$、$g = \bigcup G$ がテーブルです。行 $n$ はセット $a_n = \{k : g(n, k) = 1\}$ になりました。 $A = \{a_n : n \in \omega\}$にしましょう。名前は次のとおりです。
$$ \dot{a}_n = \{(\check{k}, \{((n, k), 1)\}) : k \in \omega\} , \qquad \dot{A} = \{(\dot{a}_n, \mathbb{1}) : n \in \omega\} . $$
$\mathcal{G}$ を、有限個の数だけを移動する $\omega$ のすべての順列のセットとする。 $M$にあります。各 $\pi \in \mathcal{G}$ は条件の行を移動します。$\pi(p)$ は $(\pi(n), k)$ の場所に値 $p(n, k)$ を持ちます。これは $\mathbb{P}$ の自己同型です。 $p$ の $n$ 行は、$\pi(p)$ の $\pi(n)$ 行です。それで
$$ \pi \dot{a}_n = \dot{a}_{\pi(n)} , \qquad \pi \dot{A} = \dot{A} . $$

::: example ex:cnch-list-name (セットは残り、リストは移動します)
$\pi$ を $0$ と $1$ に置き換えます。 $\dot{A}$ という名前には前後に同じエントリがあります。次に、$\dot{\ell} = \{(\operatorname{op}(\check{n}, \dot{a}_n), \mathbb{1}) : n \in \omega\}$ という名前を見てください。その値はリスト $n \mapsto a_n$ です。名前 $\pi \dot{\ell}$ にはエントリ $(\operatorname{op}(\check{0}, \dot{a}_1), \mathbb{1})$ があり、その値は $a_1, a_0, a_2, a_3$ で始まるリストです。 $\pi$ が他の 2 つの番号 $n$ および $n'$ を交換すると、名前も同様に移動されます。したがって、固定しておく有限の行セットではリストを所定の位置に保持できません。
:::

有限集合 $E \subseteq \omega$ の場合、$\operatorname{fix}(E)$ を、各 $n \in E$ の $\pi(n) = n$ を持つ $\pi \in \mathcal{G}$ のグループとします。

::: definition def:cnch-symmetric (遺伝的に対称的な名前)
有限集合 $E \subseteq \omega$ は、各 $\pi \in \operatorname{fix}(E)$ の $\pi \tau = \tau$ の場合、名前 $\tau \in M^{\mathbb{P}}$ の *サポート* です。名前 $\tau$ にサポートがあり、各 $\sigma \in \operatorname{dom}(\tau)$ が遺伝対称名である場合、名前 $\tau$ は **遺伝対称名** です。 $\mathrm{HS}$ を $M$ 内のこれらの名前のクラスとします。 $M[G]$ の **対称サブモデル** は次のとおりです。
$$ N = \{\tau_G : \tau \in \mathrm{HS}\} . $$
:::

@fig:cnch-symmetry は 2 列のサポートを示します。このサポートを備えた名前は、$0$ 行と $1$ 行を 1 つずつ話すことができます。他の行については、すべての行に当てはまることを同じように言うことしかできません。

::: figure fig:cnch-symmetry {fig=f9-cnch-symmetry width=0.9}
新しいリアルの列。サポート $E = \{0, 1\}$ は網掛けされています。順列 $\pi \in \operatorname{fix}(E)$ は、行 $3$ と $5$ を交換します。サポート$E$の名前は交換後も同じです。
:::

::: lemma lem:cnch-hs (HS の名前)
1. $E$ が $\tau$ および $\pi \in \mathcal{G}$ のサポートである場合、$\pi[E]$ は $\pi \tau$ のサポートです。 $\tau \in \mathrm{HS}$の場合は$\pi \tau \in \mathrm{HS}$。
2. $x \in M$ および $n \in \omega$ の場合、$\check{x}$、$\dot{a}_n$、および $\dot{A}$ という名前は $\mathrm{HS}$ にあり、$\emptyset$、$\{n\}$、および $\emptyset$ をサポートします。
3. $\sigma, \tau \in \mathrm{HS}$ に $E$ および $F$ のサポートがある場合、$E \cup F$ は $\operatorname{up}(\sigma, \tau)$ および $\operatorname{op}(\sigma, \tau)$ のサポートであり、これらの名前は $\mathrm{HS}$ にあります。

つまり、$M \subseteq N \subseteq M[G]$、および$A \in N$です。集合 $N$ は推移的です。
:::

::: proof
*パート 1.* $\rho \in \operatorname{fix}(\pi[E])$ にしましょう。次に、$\pi^{-1} \rho \pi \in \operatorname{fix}(E)$、つまり $\pi^{-1} \rho \pi \tau = \tau$ と $\rho (\pi \tau) = \pi \tau$ です。 2 番目の主張は、$\operatorname{dom}(\pi \tau) = \{\pi \sigma : \sigma \in \operatorname{dom}(\tau)\}$ 以降、レベルでの帰納法によって続きます。

*パート 2.* これは、やはりレベルでの帰納法によって、$\pi \check{x}$、$\pi \dot{a}_n$、および $\pi \dot{A}$ の式から導き出されます。

*パート 3.* $\pi \operatorname{up}(\sigma, \tau) = \operatorname{up}(\pi \sigma, \pi \tau)$ があり、$\operatorname{op}$ についても同じです。 $\pi$ が $E \cup F$ を修正すると、$E$ と $F$ も修正されます。

$\tau \in \mathrm{HS}$ を持つ $\tau_G$ の要素は、$\sigma \in \operatorname{dom}(\tau) \subseteq \mathrm{HS}$ を持つ $\sigma_G$ になります。したがって、$N$ は推移的です。
:::

## ZF は対称モデルで真です

$N$ の真理を求めるには強制法定理が必要です。 $\mathrm{HS}$ の名前 $\bar{\tau}$ については、$p \Vdash_N \varphi(\bar{\tau})$ を意味します。 $p \in G$ を含む各汎用 $G$ について、この $G$ のモデル $N$ ではステートメント $\varphi(\bar{\tau}_G)$ が true です。

::: lemma lem:cnch-truth-n (対称モデルの強制)
$\varphi(\bar{x})$ を式、$\bar{\tau}$ を $\mathrm{HS}$ の名前とします。

1. $\varphi(\bar{\tau}_G)$ は、一部の $p \in G$ が $p \Vdash_N \varphi(\bar{\tau})$ を満たす場合に限り、$N$ で true になります。
2. $\varphi$ の関係 $\Vdash_N$ は、$M$ で定義できます。
3. $\pi \in \mathcal{G}$ の場合は、$\pi(p) \Vdash_N \varphi(\pi \bar{\tau})$ の場合に限り、$p \Vdash_N \varphi(\bar{\tau})$ になります。
:::

::: proof
*パート 1 と 2。* クラス $\mathrm{HS}$ は、名前のレベルでの再帰によって $M$ で定義できます。 @def:fnam-star の条項 5 のみを変更します。$\forall x\, \varphi(x)$ の場合は、$\tau \in \mathrm{HS}$ ごとに $p \Vdash^* \varphi(\tau)$ に問い合わせます。 $=$ および $\in$ の句では、指定された名前のドメインの名前のみが使用され、これらは $\mathrm{HS}$ にあります。したがって、彼らはそのまま残ります。 @lem:fnam-star-truth の証明は一字一句徹底的に行われます。量化子のステップでは、モデルの要素が句 5 が実行される名前の値であることを使用しており、これは $N$ と $\mathrm{HS}$ に当てはまります。次に、@thm:fnam-truth と @thm:fnam-definability の証明により、パート 1 と 2 が得られます。

*パート 3.* @lem:cnch-symmetry のパート 2 の証明を繰り返します。 @lem:cnch-hs のパート 1 により、$\pi$ は $\mathrm{HS}$ を $\mathrm{HS}$ にマッピングします。したがって、$\{\tau_G : \tau \in \mathrm{HS}\} = \{(\pi \tau)_{\pi[G]} : \tau \in \mathrm{HS}\}$、フィルター $G$ および $\pi[G]$ は同じモデル $N$ を与えます。
:::

::: theorem thm:cnch-symmetric-zf (対称モデルはZFを満たします)
$N$ は、ZF の可算推移モデルです。
:::

::: proof
@thm:fnam-zfc の証明に従い、そこにあるそれぞれの名前が $\mathrm{HS}$ で取得できることを確認します。 $N$ は推移的であるため、拡張性と基礎は true であり、$\omega \in M \subseteq N$ であるため無限大です。ペアリングには$\operatorname{up}(\sigma, \tau)$があります。残りについては、$\tau, \bar{\rho} \in \mathrm{HS}$ とし、$E$ をそれらすべての 1 つのサポート、つまりサポートの結合とします。 $\pi \in \operatorname{fix}(E)$ は $\pi \tau = \tau$ を与えるため、$\sigma \in \operatorname{dom}(\tau)$ は $\pi \sigma \in \operatorname{dom}(\tau)$ を意味することに注意してください。

*組合。* $\nu = \{(\rho, \mathbb{1}) : \rho \in \operatorname{dom}(\sigma) \text{ for some } \sigma \in \operatorname{dom}(\tau)\}$ にしましょう。 $\pi \in \operatorname{fix}(E)$ の場合は、$\pi \rho \in \operatorname{dom}(\pi \sigma)$ と $\pi \sigma \in \operatorname{dom}(\tau)$。したがって、$E$ は $\nu$ および $\nu \in \mathrm{HS}$ のサポートです。先ほどと同様、$\bigcup \tau_G \subseteq \nu_G$。

*別れ* しましょう
$$ \nu = \{(\sigma, p) \in \operatorname{dom}(\tau) \times \mathbb{P} : p \Vdash_N \sigma \in \tau \wedge \varphi(\sigma, \bar{\rho})\} . $$
$\pi \in \operatorname{fix}(E)$ と $(\sigma, p) \in \nu$ とします。 $\pi$ は $\tau$ と $\bar{\rho}$ を修正するため、@lem:cnch-truth-n、$\pi(p) \Vdash_N \pi \sigma \in \tau \wedge \varphi(\pi \sigma, \bar{\rho})$ のパート 3 によって。つまり$(\pi \sigma, \pi(p)) \in \nu$。同じことが $\pi^{-1}$ にも当てはまり、$\pi \nu = \nu$ にも当てはまります。したがって、$\nu \in \mathrm{HS}$。補題のパート 1 では、$M[G]$ の証明と同様に、$\nu_G = \{x \in \tau_G : \varphi(x, \bar{\rho}_G) \text{ is true in } N\}$ が得られます。

*冪集合* $\mu \in \mathrm{HS}$と$\mu \subseteq \operatorname{dom}(\tau) \times \mathbb{P}$をすべて合わせたセットを$S \in M$とし、$\nu = S \times \{\mathbb{1}\}$とします。 $\pi \in \operatorname{fix}(E)$ および $\mu \in S$ には、$\pi \mu \in S$ があります。したがって、$E$ は $\nu$ および $\nu \in \mathrm{HS}$ のサポートです。 $x \in N$ を $x \subseteq \tau_G$ とし、$x = \rho_G$ を $\rho \in \mathrm{HS}$ とします。名前
$$ \mu = \{(\sigma, p) \in \operatorname{dom}(\tau) \times \mathbb{P} : p \Vdash_N \sigma \in \rho\} $$
分離の引数により、サポートとして $E$ の和集合と $\rho$ のサポートを持ちます。したがって、以前と同様に $\mu \in S$、および $\mu_G = x$ になります。したがって、$x \in \nu_G$。

*置換。* $x \in \tau_G$ ごとに、$\varphi(x, y, \bar{\rho}_G)$ が $N$ で true となるような $y \in N$ が 1 つだけあると仮定します。 $M$ には、このプロパティを持つセット $S_0 \subseteq \mathrm{HS}$ があります。一部の $\mu \in \mathrm{HS}$ で $\sigma \in \operatorname{dom}(\tau)$、$p \in \mathbb{P}$、および $p \Vdash_N \varphi(\sigma, \mu, \bar{\rho})$ の場合、これは一部の $\mu \in S_0$ に当てはまります。これは以前と同様に $M$ での置き換えから続きます。 $S = \{\pi \mu : \pi \in \mathcal{G},\ \mu \in S_0\}$と$\nu = S \times \{\mathbb{1}\}$としましょう。次に、$\emptyset$ は $\nu$ および $\nu \in \mathrm{HS}$ のサポートです。 $M[G]$ の証明と同様に、各セット $y$ は $\nu_G$ 内にあります。
:::

選択はどこで止まるのでしょうか？ $M[G]$ の証明では、$M$ に $\operatorname{dom}(\tau)$ をリストし、値のリストの名前を書きました。その名前では、各 $\sigma \in \operatorname{dom}(\tau)$ に独自の番号が付けられます。順列は $\sigma$ を移動しますが、その番号は移動しません。したがって、通常、この名前には裏付けがありません。

## 新しいレアルのリストはありません

この議論は、1 つの名前が間違っていることを示しています。 $N$ にリストがないことはまだ示されていません。このためには、対称補題が必要です。

::: theorem thm:cnch-no-choice (コーエン氏: 対称モデルでは選択が失敗する)
$N$ では、セット $A$ は無限であり、$\omega$ から $A$ への 1 対 1 関数はありません。したがって、選択公理は $N$ では false になります。 $N$ のすべての実数のセットは、$N$ では適切に順序付けできません。
:::

::: proof
セット $a_n$ は、ペアごとに @lem:cnch-rows によって異なります。したがって、$A$ は無限です。

$f \in N$ が $\omega$ から $A$ への 1 対 1 関数であるとします。 $f = \dot{f}_G$ を $\dot{f} \in \mathrm{HS}$ とし、$E$ を $\dot{f}$ のサポートとします。 $E$ は有限で、$f$ は無限に多くの値を持つため、$m \in \omega$ と $n \notin E$ と $f(m) = a_n$ が存在します。 @lem:cnch-truth-n のパート 1 には、$q \in G$ という条件があります。
$$ q \Vdash_N \text{"} \dot{f} \text{ is a function and } \dot{f}(\check{m}) = \dot{a}_n \text{"} . $$
条件 $q$ は有限です。したがって、$q$ の行 $n'$ が空になるような $n' \ne n$ を持つ $n' \notin E$ があります。 $\pi \in \mathcal{G}$ を $n$ と $n'$ に交換します。次に、$\pi \in \operatorname{fix}(E)$、つまり $\pi \dot{f} = \dot{f}$ です。補題のパート 3 は次のようになります。
$$ \pi(q) \Vdash_N \text{"} \dot{f} \text{ is a function and } \dot{f}(\check{m}) = \dot{a}_{n'} \text{"} . $$

*$q$ と $\pi(q)$ の条件は互換性があります。* $n$ と $n'$ を除くすべての行で、それらは等しいです。 $q$ では行 $n'$ が空であったため、$\pi(q)$ では行 $n$ は空です。 $q$ の $n'$ 行は空です。したがって、$r = q \cup \pi(q)$ は関数であり、両方を拡張します。

$H$ を $r \in H$ と総称します。 $H$ の対称モデルでは、$m$ での $\dot{f}$ の値は、$H$ のテーブルの行 $n$ および行 $n'$ に等しくなります。しかし、2行は異なります。この矛盾は、$f$ が存在しないことを示しています。

選択した公理が $N$ で真である場合、$N$ には $A$ の整った順序が存在し、無限の整った集合には $\omega$ からの 1 対 1 マップが含まれます。 $N$ のすべての実数を適切に並べると、$A \subseteq \mathcal{P}(\omega)$ 以降、$A$ の 1 つが得られます。
:::

$\omega$ から $X$ への 1 対 1 関数がない場合、集合 $X$ は **デデキント有限集合** です。それぞれの有限集合はデデキント有限です。 ZFC ではその逆が当てはまります。 ZF では失敗する可能性があり、$A$ がその例です。空ではないセットの *可算* ファミリーのそれぞれが $N$ に選択関数を持っていたと仮定します。各 $n$ に対して、$n$ から $A$ への 1 対 1 関数を選択し、これらの有限リストを順番に書くことができます。繰り返しがなければ、これは $\omega$ から $A$ への 1 対 1 の関数になります。したがって、可算選択であっても、$N$ では false になります。

::: corollary cor:cnch-ac (選択は ZF から独立しています)
ZF が一貫している場合、ZF は選択公理もその否定も証明しません。
:::

::: proof
@thm:gchl-consistency までに、ZFC は一貫しています。したがって、ZF は選択の否定を証明しません。 ZF が選択公理を証明すると仮定します。証明には、ZF の公理の有限リスト $\Delta$ が使用されます。 $\Delta$ の公理に対する @thm:cnch-symmetric-zf の証明、および @thm:cnch-no-choice の証明では、$M$ の ZFC の有限個の公理を使用します。 @thm:absm-ctm により、これらの公理の可算推移モデル $M$ が存在します。その対称モデル $N$ では、$\Delta$ のすべての公理が true であり、選択は false です。これは不合理です。したがって、ZFC は最初の文に対して矛盾を証明します。
:::

::: pitfall
$M[G]$ では、セット $A$ は数えられます。リスト $n \mapsto a_n$ がそこにあります。 $N$ では、そのようなリストがないため、数えられません。しかし、$N$では「大きい」わけではありません。無限の可算集合はそれに適合しません。選択の余地のないモデル内のセットのサイズは、すべて比較できるわけではありません。
:::

::: check chk:cnch-symmetric
1. $\pi$ を $0$ と $1$ に交換し、$q = \{((0, 0), 1), ((1, 0), 0), ((2, 5), 1)\}$ にします。 $\pi(q)$ を見つけます。 $q$と$\pi(q)$には互換性がありますか? @thm:cnch-no-choice の証明にこれが問題ないのはなぜですか?
2. $\operatorname{up}(\dot{a}_2, \dot{a}_7)$ および $\{(\dot{a}_n, \mathbb{1}) : n \ge 3\}$ という名前の最小のサポートを指定します。
3. 名前 $\tau = \{(\dot{a}_n, \mathbb{1}) : n \text{ is even}\}$ のセット $\{a_n : n \text{ is even}\}$ は $\tau_G$ と等しいですか?この名前にサポートはありますか?
4. @def:cnch-symmetric のサポート $E = \emptyset$ のみを許可するとします。 $\dot{A}$ という名前はまだ遺伝的に対称ですか?
:::
