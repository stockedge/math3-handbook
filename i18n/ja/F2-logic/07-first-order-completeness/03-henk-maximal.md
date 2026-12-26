---
title: マキシマル・ヘンキン理論
---

計画の第 2 ステップでは、$\mathcal{L}^{+}$ の文に対して第 4 章のリンデンバウムの補題を繰り返します。リスト内の文、最大一貫性の一次形式、および最大化が与える特性が必要で、量詞の 2 つの部分が必要になります。

## 証人の言語の文章は数えられるほどある

::: lemma lem:henk-formulas-countable (目撃者の言語は数えられる)
$\mathcal{L}$ を可算とします。したがって、$\mathcal{L}^{+}$ は可算であり、$\mathcal{L}^{+}$ の文のセットも可算です。したがって、$\mathcal{L}^{+}$ の各文が出現するリスト $\sigma_0, \sigma_1, \sigma_2, \dots$ があります。
:::

::: proof
$\mathcal{L}$は可算であるため、論理記号と$\mathcal{L}$〜$\mathbb{N}$の記号から単射写像$e$が存在します。ステージ上で帰納的に $\mathcal{L}^{+}$ のシンボル上にマップ $e^{+}$ を定義します。古いシンボル $s$ は $e^{+}(s) = 2 e(s)$ になります。 $\mathcal{L}_n$ のシンボルの文字列 $s_1 \cdots s_k$ は数値 $\gamma(e^{+}(s_1), \dots, e^{+}(s_k))$ を取得します。ここで、$\gamma$ は @prop:card-finite-sequences の単射写像であり、文字列 $\sigma$ の数値を $\langle \sigma \rangle$ と書きます。 $\mathcal{L}_n$ の文 $\sigma$ の証人 $c_\sigma$ は、$e^{+}(c_\sigma) = 2 \langle \sigma \rangle + 1$ を取得します。 $n$ の帰納法により、$e^{+}$ は $\mathcal{L}_n$ のシンボルに対して単射であるため、$\sigma \mapsto \langle \sigma \rangle$ は $\mathcal{L}_n$ の文字列に対して単射です。次に、偶数と奇数が重複しないため、$e^{+}$ は $\mathcal{L}_{n + 1}$ に対して単射的になります。したがって、$e^{+}$ は $\mathcal{L}^{+}$ に対して単射的であり、$\mathcal{L}^{+}$ は可算です。 $\mathcal{L}^{+}$ の文上のマップ $\sigma \mapsto \langle \sigma \rangle$ も単射なので、文の集合は可算です。無限に多くの証人 $c$ のそれぞれに対して $c = c$ が含まれるため、これは無限です。
:::

証明には選択はありません。$\mathcal{L}^{+}$ の各シンボルの番号は公式によって与えられます。これは、プログラムが文をリストする必要がある @sec:henk-consequences にとって重要です。

## 目撃者との最大限の一貫性のある理論

::: definition def:henk-henkin-theory (最大整合理論とヘンキン理論)
$T$ を言語 $\mathcal{L}'$ の理論とする。この場合、$T$ が一貫していて、$\mathcal{L}'$ と $\sigma \notin T$ の各文 $\sigma$ について、理論 $T \cup \{\sigma\}$ が矛盾している場合、$T$ は *最大一貫理論* です。 $\mathcal{L}'$ の理論 $T$ は、$\mathcal{L}'$ の各文 $\exists x \, \varphi$ に対して、$T \vdash \exists x \, \varphi \to \varphi[c/x]$ を持つ $\mathcal{L}'$ の定数記号 $c$ が存在する場合、**ヘンキン理論**です。
:::

::: lean def:henk-henkin-theory
:::

$\mathcal{L}$ の各理論 $T$ について、$\mathcal{L}^{+}$ の理論 $T \cup W$ はヘンキン理論です。これは、$\mathcal{L}^{+}$ の各文 $\exists x \, \varphi$ が $W$ に証人公理を持っているためです。 $\mathcal{L}^{+}$ のそれぞれの大きな理論もヘンキン理論です。 $\mathcal{L}$ の理論 $T$ は通常 1 つではありません。$\mathcal{L} = \{P\}$ には定数がまったくありません。

::: proposition prop:henk-maximal-properties (最大一貫性のあるヘンキン理論の性質)
$T^{*}$ を $\mathcal{L}'$ の最大一貫性のあるヘンキン理論とする。 $\mathcal{L}'$ のすべての文 $\sigma$ および $\tau$、および $x$ 以外に自由変数を持たない $\mathcal{L}'$ の各式 $\varphi$ について:

1. $T^{*} \vdash \sigma$の場合は$\sigma \in T^{*}$。
2. $\bot \notin T^{*}$;
3. $\sigma$ と $\neg \sigma$ のちょうど 1 つが $T^{*}$ にあります。
4. $\sigma \in T^{*}$ および $\tau \in T^{*}$ の場合に限り、$\sigma \wedge \tau \in T^{*}$。
5. $\sigma \in T^{*}$ または $\tau \in T^{*}$ の場合に限り、$\sigma \vee \tau \in T^{*}$。
6. $\sigma \notin T^{*}$ または $\tau \in T^{*}$ の場合に限り、$\sigma \to \tau \in T^{*}$。
7. $\exists x \, \varphi \in T^{*}$ 終了した期間 $t$ の $\varphi[t/x] \in T^{*}$ の場合に限り、$\exists x \, \varphi \in T^{*}$。
8. 終了した各期間 $t$ が $\varphi[t/x] \in T^{*}$ の場合に限り、$\forall x \, \varphi \in T^{*}$。
:::

::: proof
パート 1 ～ 6 には、@prop:psc-maximal-properties の証明があり、公式の代わりに文章が表示されます。これらの証明では、第 3 章のルール、カット、および @prop:psc-consistent-iff の事実が使用されており、これらは理論 (@sec:fnd-theories) にも当てはまります。

7. $\exists x \, \varphi \in T^{*}$ にしましょう。 $T^{*}$ はヘンキン理論なので、定数 $c$ の $T^{*} \vdash \exists x \, \varphi \to \varphi[c/x]$ なので、${\to}\mathrm{E}$ は $T^{*} \vdash \varphi[c/x]$ になります。パート 1、$\varphi[c/x] \in T^{*}$、および $c$ は非公開の用語です。逆に、クローズドターム $t$ の場合は $\varphi[t/x] \in T^{*}$ とします。クローズタームは $x$ の代わりに使用できるため、${\exists}\mathrm{I}$ は $T^{*} \vdash \exists x \, \varphi$ を与え、パート 1 は $\exists x \, \varphi \in T^{*}$ を与えます。
8. $\forall x \, \varphi \in T^{*}$ の場合、$t$ という用語を含む ${\forall}\mathrm{E}$ は $T^{*} \vdash \varphi[t/x]$ となり、パート 1 が適用されます。逆に、$\forall x \, \varphi \notin T^{*}$とします。パート 3、$\neg \forall x \, \varphi \in T^{*}$ による。 @prop:fnd-quantifier-negation のパート 1 と $\exists x \, \neg \varphi \in T^{*}$ のパート 1 による。パート 7 までに、$(\neg \varphi)[t/x] = \neg \varphi[t/x]$ 以降、一部のクローズドターム $t$ については $\neg \varphi[t/x] \in T^{*}$ になります。パート 3、$\varphi[t/x] \notin T^{*}$ による。
:::

::: lean prop:henk-maximal-properties
:::

パート 7 と 8 は、満足の定義の $\exists$ および $\forall$ の条項の形式になっており、要素の代わりに閉じた用語が含まれています。パート 7 では、左から右の方向に証人が必要です。次に、パート 8 はパート 7 から続きます。証人がいない場合、パート 7 は失敗します。$\mathcal{L} = \{c, P\}$ では、理論 $\{\exists x \, P(x), \neg P(c)\}$ は一貫しており、$\exists x \, P(x)$ と文のない $P(t)$ (@exr:henk-no-witness) を含む最大の一​​貫した拡張子があります。

## 証人によるリンデンバウムの補題

::: theorem thm:henk-lindenbaum (ヘンキン理論に対するリンデンバウムの補題)
$\mathcal{L}$ を可算とし、$T$ を $\mathcal{L}$ の一貫した理論とします。次に、$\mathcal{L}^{+}$ と $T \cup W \subseteq T^{*}$ の最大一貫性のあるヘンキン理論 $T^{*}$ が存在します。
:::

::: proof
@thm:henk-witness-conservative により、$T \cup W$ は一致します。 $\sigma_0, \sigma_1, \dots$ を @lem:henk-formulas-countable のリストとし、再帰によって $\mathcal{L}^{+}$ 内の理論 $T_n$ を定義します。
$$ T_0 = T \cup W, \qquad T_{n + 1} = \begin{cases} T_n \cup \{\sigma_n\} & \text{if } T_n \cup \{\sigma_n\} \text{ is consistent}, \\ T_n & \text{otherwise}. \end{cases} $$
$T^{*}$ をすべての $T_n$ の和集合とします。 @thm:psc-lindenbaum の証明は、$T^{*}$ が一貫していて最大であることを一言一句示します。 $T^{*}$ からの $\bot$ の導出には、有限の多くの未解決の仮定があるため、それらはすべて 1 つの $T_N$ に収まります。また、文 $\sigma_n \notin T^{*}$ はステップ $n$ で追加されていないため、$T_n \cup \{\sigma_n\} \subseteq T^{*} \cup \{\sigma_n\}$ は矛盾しています。 $W \subseteq T^{*}$ なので、$T^{*}$ 理論はヘンキン理論です。
:::

証人たちは最初から全員揃っているので、再帰は第 4 章のものと変わらずです。 @fig:henk-enumeration は、小さな理論の最初のステップに従います。

::: example ex:henk-enumeration (再帰の最初のステップ)
単項関係記号 $P$ を持つ $\mathcal{L} = \{P\}$ と、$T = \{\exists x \, P(x), \exists x \, \neg P(x)\}$ とします。 $\exists x \, P(x)$ と $\exists x \, \neg P(x)$ の証人には $a$ と $b$ と書きます。 $T \cup W$ から、${\to}\mathrm{E}$ は $P(a)$ と $\neg P(b)$ を与えます。 $\mathcal{L}^{+}$ の文のリストが $a = b$、$P(a)$、$P(b)$、$\forall x \, P(x)$、$\exists x \, (x = a)$ で始まるとします。

- $a = b$ は追加されません。$a = b$ と $P(a)$ から、${=}\mathrm{E}$ は $P(b)$ を与え、$\neg P(b)$ を使用すると $\bot$ を与えます。
- すでに $T_1 \vdash P(a)$ があるため、$P(a)$ が追加されます。
- $T_2 \vdash \neg P(b)$ 以降、$P(b)$ は追加されません。
- $\forall x \, P(x)$ は追加されません。$b$ という用語を含む ${\forall}\mathrm{E}$ は $P(b)$ になります。
- $\exists x \, (x = a)$ は、${=}\mathrm{I}$ と ${\exists}\mathrm{I}$ によって追加されます。その証人 $d$ は $\mathcal{L}_2$ の定数であり、証人公理は $d = a$ を与えます。

追加されない文も決定されます。その否定はリストの後ろにあり、その後追加されます。次のセクションのモデルという用語では、$a$ と $d$ は同じ要素に名前を付け、$b$ は別の要素に名前を付けます。
:::

::: figure fig:henk-enumeration {fig=f2-henk-enumeration width=0.95}
$T = \{\exists x \, P(x), \exists x \, \neg P(x)\}$ の @thm:henk-lindenbaum の証明の最初の 5 つのステップ。理論は $T \cup W$ から始まります。リストの各文は追加 (黒マーク) またはスキップ (白抜きマーク) されます。理由はその右側にあります。これまでの理論が否定を導き出すときに文がスキップされます。 $\exists x \, (x = a)$ が入力されると、その証人 $d$ と $W$ からの公理により $d = a$ が得られます。
:::

再帰は定義であり、プログラムではありません。 $T_n \cup \{\sigma_n\}$ が一貫しているかどうかを判断するには、$\bot$ の導出が存在しないことを知る必要があり、導出による検索では一般にこれを示すことができません。したがって、$T^{*}$ は存在しますが、一般的には計算できません。 @sec:henk-consequences はこの点に戻ります。

::: check chk:henk-maximal
1. $T^{*}$ を @ex:henk-enumeration と同様にします。 $\exists x \, \neg (x = a) \in T^{*}$ですか？クローズドタームに $t$ と $\neg (t = a) \in T^{*}$ という名前を付けます。
2. 最大一貫理論には、@prop:henk-maximal-properties のパート 5 とパート 3 を含む、各文 $\sigma$ の $\sigma \vee \neg \sigma$ が含まれていることを示します。
3. その8の証明で、$T^{*}$がヘンキン理論であるということはどの方向で使用されましたか?
:::
