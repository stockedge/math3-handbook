---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:henk-statement
1. $\forall x \, P(x)$ のモデルでは、各要素は $P$ にあるため、$\exists x \, \neg P(x)$ は false になります。この理論にはモデルがないため、形式 (B) によれば一貫性がありません。
2. $T$ は $\forall x \, \forall y \, (x = y)$ を導出できません。健全性により、2 つの要素を持つモデルではこれが当てはまります。 $T$ が否定を導出するかどうかは、$T$ に依存します。 $\{\exists x \, \exists y \, \neg (x = y)\}$ 理論はそれを導き出しますが、1 つの要素のモデルを含む理論はそれを導き出しません。
3. ステップ 4. 証人なしで構築された理論の一貫した最大の拡張には、各クローズターム $t$ の $\exists x \, P(x)$ および $\neg P(t)$ が含まれます。その項モデルは $P$ を空にするため、その中の $\exists x \, P(x)$ は false になります。
:::

::: answer chk:henk-witnesses
1. 文 $\exists x \, (x = c_{\exists x \, P(x)})$ は $\mathcal{L}_1$ にあり、$\mathcal{L}_0$ にはありません。したがって、その証人は $\mathcal{L}_2$ にあります。文 $\exists x \, \exists y \, \neg (x = y)$ は $\mathcal{L}_0$ にあるため、その証人は $\mathcal{L}_1$ にあります。
2. $\{0, 1\}$ と $c = 0$ および $P = \{1\}$ はモデルであるため、$S$ は一貫しています。公理 $\exists x \, P(x) \to P(c)$ を使用すると、${\to}\mathrm{E}$ は $P(c)$ を与え、$\neg P(c)$ を使用すると、$\bot$ を与えます。
3. この証明では、$c$ を $y$ に置き換え、その後、${\forall}\mathrm{E}$ を $x$ という用語とともに使用して、$\varphi[y/x]$ から $\varphi$ に戻ります。 $\exists y \, \neg (x = y)$ のように、$y$ が $\varphi$ にバインドされて発生した場合、$\varphi[y/x]$ は $y$ をキャプチャします。これは $\exists y \, \neg (y = y)$ となり、$y$ は $x$ の代わりにはなりません。
:::

::: answer chk:henk-maximal
1. はい。 $\neg (a = b) \in T^{*}$、対称性から $T^{*} \vdash \neg (b = a)$ が得られるため、${\exists}\mathrm{I}$ から $\exists x \, \neg (x = a)$ が得られ、これはパート 1 による $T^{*}$ に含まれます。 用語 $t = b$ には $\neg (b = a) \in T^{*}$ があります。
2. パート 3、$\sigma \in T^{*}$ または $\neg \sigma \in T^{*}$。どちらの場合も、パート 5 では $\sigma \vee \neg \sigma \in T^{*}$ が得られます。
3. 右から左への方向。左から右にパート 7 を使用しますが、これには証人が必要です。
:::

::: answer chk:henk-term-model
1. $10 - 1 = 9$ は $3$ で割り切れるので、$f^{10}(c) \in [f(c)]$ になります。
2. 無限にたくさんあります。クラスは $n \geq 0$ の $\{f^n(c), f^n(d)\}$ です。 $\mathbb{N}$ と $c = d = 0$ および $f$ のマップ $n \mapsto n + 1$ は、$f^n(c)$ の値が $n$ である $T$ のモデルであるため、それらは異なります。
3. $f^{\mathfrak{B}}$ はクラスごとに定義する必要があります。また、$S$ の項が値を与えない場合にも定義する必要があります。 $\{c, f\}$ の深さ $d$ の $S$ の場合、$v = f^d(c)$ という用語は $S$ にあり、$f(v)$ は含まれていないため、$f^{\mathfrak{B}}([v])$ には値が必要です。 $\star$ では、どのクラスであるかを決める必要はありません。
:::

::: answer chk:henk-completeness
1. パート 1、3、7、および @prop:fnd-quantifier-negation のパート 1。
2. $\mathcal{L}^{+}$ の証人から、たとえば $\exists x \, (x = x)$ の証人、これは各言語の文です。
3. $\sigma$ が有効でない場合、$\neg \sigma$ にはモデルがあるため、$\{\neg \sigma\}$ は @cor:fnd-consistent-if-model によって一貫性を持つことになります。 @cor:henk-countable-model により、$\sigma$ が false となる可算モデルが得られます。
:::

::: answer chk:henk-consequences
1. $\forall$ で始まる文字列は無数にあるため、プログラムは、ほとんどの派生プログラムなど、別の記号で始まる文字列に到達することはありません。長さによる順序では、各文字列の前に有限個の文字列があります。
2. これは有効です。ユニバースは空ではないため、各構造で $\exists x \, (x = x)$ が真となり、その意味も同様です。 @prop:henk-listable によって、プログラムはそれを出力します。
3. $T$ の結果についてプログラムを実行し、$\sigma$ または $\neg \sigma$ が出力されるまで待ちます。 $T$が$\sigma$を決めるので、どちらかが来ます。 $\sigma$ の場合は「はい」、$\neg \sigma$ の場合は「いいえ」と答えてください。一貫した $T$ は両方を導出しないため、答えは正しいです。
:::

## 演習

::: solution exr:henk-closed-terms
1. 深さは最大 $1$: $c$ および $f(c)$。深さは最大 $2$: 3 項。
2. 最大の深さは $1$: $a$、$b$、$g(a, a)$、$g(a, b)$、$g(b, a)$、および $g(b, b)$。深さは最大 $2$: $2 + 6^2 = 38$ 項です。
3. この言語には定数記号がないため、閉じられた用語がありません。文 $\exists x \, P(x)$ は $\mathcal{L}_0$ にあり、$\mathcal{L}_1$ で証人 $c$ を取得します。 $\mathcal{L}_1$ のクローズド条件は、$n \geq 0$ と $\mathcal{L}_1$ の各証人 $d$ に対して $f^n(d)$、$\mathcal{L}$ の各 $\exists$ 文に対して 1 つです。
:::

::: solution exr:henk-two-constants
合同により、各 $n$ の $T \vdash f^{n + 1}(a) = f^n(b)$。クラスは、$n \geq 0$ の $\{a\}$ および $\{f^n(b), f^{n + 1}(a)\}$ で、$f^{\mathfrak{A}_T}$ は、$[a]$ を $[b]$ に、$[f^n(b)]$ を $[f^{n + 1}(b)]$ に送信します。クラスは異なります。 $\mathbb{N}$ と $a = 0$、$b = 1$、および $f$ マップ $n \mapsto n + 1$ は、$T$ のモデルで、$a$ の値は $0$ で、$f^n(b)$ の値は $n + 1$ です。同じ型式で$T \nvdash a = b$もございます。 $\mathfrak{A}_T$ は、@prop:henk-well-defined のパート 3 による $T$ のモデルです。
:::

::: solution exr:henk-two-derivations
まず、$[\neg \alpha]^1$ と $[\alpha]^2$ を仮定します。 ${\to}\mathrm{E}$ は $\bot$ を与え、${\bot}\mathrm{E}$ は $\beta$ を与え、${\to}\mathrm{I}^2$ は $\alpha \to \beta$ を与えます。 $\neg (\alpha \to \beta)$ の場合、${\to}\mathrm{E}$ は $\bot$ を与え、RAA$^1$ は $\alpha$ を与えます。 2 番目: $\beta$ から、排出リーフのない ${\to}\mathrm{I}$ は $\alpha \to \beta$ を与え、$\neg (\alpha \to \beta)$ を備えた ${\to}\mathrm{E}$ は $\bot$ を与えます。最初の 1 つだけが RAA を使用します。
:::

::: solution exr:henk-not-model
唯一の閉じた項は $c$ であるため、項モデルには 1 つの要素 $[c]$ があります。 $T \nvdash P(c)$。$T$ には $\neg P(c)$ が含まれており、一貫性があるため (モデル: $\{0, 1\}$ と $c = 0$ および $P = \{1\}$)。したがって、$P^{\mathfrak{A}_T}$ は空で、$\exists x \, P(x)$ は false です。ステップ 1 と 2 はスキップされました。ステップ 1 では、$P(d)$ を持つ証人 $d$ を追加します。
:::

::: solution exr:henk-witness-tree
左側の部分: $\chi$ から、項 $y$ を含む ${\forall}\mathrm{E}$ は $\neg (\exists x \, P(x) \to P(y))$ を与え、@exr:henk-two-derivations の最初の導出は $\exists x \, P(x)$ を与えます。右側の部分: $\chi$ から、$x$ という用語を含む ${\forall}\mathrm{E}$ は $\neg (\exists x \, P(x) \to P(x))$ になります。 $[P(x)]^1$より、排出葉なしの${\to}\mathrm{I}$は$\exists x \, P(x) \to P(x)$、${\to}\mathrm{E}$は$\bot$となります。ルートは ${\exists}\mathrm{E}^1$ で、左が大前提、右が小前提で、$\bot$ となります。変数 $x$ は $\bot$ では自由ではなく、小前提のもう 1 つの未解決の仮定は文 $\chi$ です。
:::

::: solution exr:henk-numerals
クローズド条件は $n \geq 0$ の $S^n(0)$ です。 $m \neq n$ の場合、$\mathbb{N}$ では方程式が偽であるため、$\nvdash S^m(0) = S^n(0)$ になります。したがって、各クラスには 1 つのタームがあり、$[S^n(0)] \mapsto n$ は全単射です。 $0^{\mathfrak{A}}$ を $0$ に、$S^{\mathfrak{A}}([S^n(0)]) = [S^{n + 1}(0)]$ を $n + 1$ に送信するため、これは同型写像です。 $\forall x \, \neg (S(x) = 0)$ という文は $\mathbb{N}$ で true になります。 $\{S(S(0)) = 0\}$ の項モデルでは、要素 $[S(0)]$ には $S^{\mathfrak{A}}([S(0)]) = [S(S(0))] = [0]$ があるため、この文は誤りとなります。
:::

::: solution exr:henk-witness-semantic
$\mathfrak{B}_0 = \mathfrak{B}$ にしましょう。 $\mathfrak{B}_n$ から $\mathcal{L}_n$ への拡張が与えられた場合、$\mathcal{L}_n$ の文 $\sigma = \exists x \, \varphi$ のそれぞれの新しい証人 $c_\sigma$ を解釈します。 $\mathfrak{B}_n \models \sigma$ の場合、$\varphi$ が保持する要素 $a$ を選択し、$c_\sigma$ に名前を付けます。それ以外の場合は、$c_\sigma$ に任意の要素の名前を付けます。置換補題により、$\varphi$ が $c_\sigma$ の値で成立するとき、$\varphi[c_\sigma/x]$ は $\mathfrak{B}_{n + 1}$ で成立します。したがって、$\sigma$ の証人公理は $\mathfrak{B}_{n + 1}$ にも当てはまります。展開の結合は $\mathfrak{B}^{+}$ であり、各 $\mathcal{L}_n$ の文はその中に真理値を保持します。証明では各証人の要素を選択しますが、宇宙が数えられない場合には選択の公理が必要です。それは $T$ のモデルから始まり、モデルの存在は完全性定理が証明しなければならない主張です。
:::

::: solution exr:henk-no-witness
$\mathfrak{B}$ はモデル (@cor:fnd-consistent-if-model) であるため、$T^{*}$ は一貫しています。 $\sigma \notin T^{*}$ の場合、$\mathfrak{B}$ では $\neg \sigma$ が真となるため、$\neg \sigma \in T^{*}$ と $T^{*} \cup \{\sigma\}$ は矛盾します。 $1 \in P^{\mathfrak{B}}$ 以降、$\exists x \, P(x)$ は $\mathfrak{B}$ で true になります。唯一の閉じた項は $c$ であり、$P(c)$ は $\mathfrak{B}$ では false です。唯一の可能な証人は $c$ であり、$\mathfrak{B}$ では $\exists x \, P(x) \to P(c)$ は false であるため、$T^{*}$ はそれを導出しません。
:::

::: solution exr:henk-equational
$E$、$E \vdash t = u$、@prop:henk-well-defined のパート 3 による $\mathfrak{A}_E \models t = u$ の各方程式 $t = u$ について。つまり$\mathfrak{A}_E \models E$。 $E \models t = u$ の場合は $\mathfrak{A}_E \models t = u$、パート 3 では $E \vdash t = u$ が与えられます。アトミックではない文 $\sigma$ の場合、$\mathfrak{A}_E$ の真理は $E \vdash \sigma$ を与える必要はありません。言語 $\{c\}$ の $E = \varnothing$ の場合、モデルという用語には 1 つの要素があるため、その中の $\forall x \, \forall y \, (x = y)$ は true になります。しかし$\nvdash \forall x \, \forall y \, (x = y)$は、健全性と2つの要素を備えたモデルです。
:::

::: solution exr:henk-compute
最初のセットでは、深さ $3$ が小さすぎます。$f^5(c)$ には深さ $5$ があり、`Closure` はエラーを返します。 $5$ の深さには 1 つのクラスがあります。$f^5(c) = f^2(f^3(c))$ と $f^3(c) = c$ では $f^2(c) = c$ が得られ、$f^3(c) = c$ では $f(c) = c$ が得られます。深さ $1$ の 2 番目のセットには、$\{a, g(a, b)\}$、$\{b, g(a, a)\}$、$\{g(b, a)\}$、および $\{g(b, b)\}$ の 4 つのクラスがあります。 $3$ の深さでは、$1446$ 用語は $256$ クラスに分類されます。決定関数は、$t$、$u$、および $E$ の項の最大の深さとして $d$ を取り、`Closure` および `Same` を呼び出します。否定的な答えの場合、`Structure` が返され、`Value` は、$E$ の各方程式の両辺に等しい値を与え、$t$ と $u$ には異なる値を与えます。
:::

::: solution exr:henk-truth-lemma-fails
唯一の閉じた項は $c$ であるため、$\mathfrak{A}_{T^{*}}$ には 1 つの要素 $[c]$ があり、$P(c) \notin T^{*}$ なので $P^{\mathfrak{A}}$ は空になります。 @prop:henk-maximal-properties のパート 7 は左から右に失敗するため、$\exists$ のケースは失敗します。 $\sigma = \exists x \, P(x)$ は $T^{*}$ にあり、用語モデルでは false です。 $\mathfrak{B}$ には 2 つの要素があるため、$\tau = \forall x \, \forall y \, (x = y)$ は用語モデルに当てはまりますが、$T^{*}$ には当てはまりません。
:::

::: solution exr:henk-compactness
1. $T$ からの $\bot$ の導出には有限の多くの未解決の仮定があり、それらは $\bot$ を導出する $T$ の有限のサブセットを形成します。
2. 各有限サブセットにはモデルがあるため、@cor:fnd-consistent-if-model によって一貫性があります。パート 1 では $T$ に一貫性があり、@thm:henk-model-existence ではモデルが存在します。
3. $T' = T \cup \{\lambda_n : n \geq 1\}$ にしましょう。 $T'$ の有限サブセットは、一部の $N$ の $T \cup \{\lambda_1, \dots, \lambda_N\}$ にあり、少なくとも $N$ 要素を持つ $T$ のモデルは、@prop:fol-at-least-n によるそのモデルです。パート 2 で $T'$ にモデルがあり、@prop:fol-at-least-n のパート 3 でモデルが無限になります。
:::

::: solution exr:henk-no-equality
$T^{*}$ を最大一貫性のあるヘンキン理論とする。ユニバースは、$\mathcal{L}^{+}$ の閉じた項のセットであり、$c^{\mathfrak{A}} = c$、$f^{\mathfrak{A}}(t_1, \dots, t_n) = f(t_1, \dots, t_n)$、および $R^{\mathfrak{A}}$ は、$R(t_1, \dots, t_n) \in T^{*}$ とのタプルのセットです。何も明確に定義する必要はないため、@prop:henk-congruence は必要ありません。$t^{\mathfrak{A}} = t$ は即時であり、真理補題は方程式の大文字と小文字を失います。言語 $\mathcal{L}^{+}$ には、文 $\exists x \, P(x)$、$\exists x \, (P(x) \wedge P(x))$ などのように無限に多くの証人があり、それぞれの証人は異なる要素です。したがって、宇宙は無限です。構造 $\mathfrak{B}$ が与えられた場合、$\mathfrak{B}'$ に各要素の 2 つのコピーがあり、それぞれの関係が元の要素で成立する場合も維持されます。式の帰納法により、$\mathfrak{B}$ と $\mathfrak{B}'$ は、コピーをオリジナルに一致させる割り当ての下で、等価性なしで同じ式を満たします。構造 $\mathfrak{B}'$ には要素が 1 つだけ含まれることはありません。そのため、等価性のない文は「最大 1 つの要素」とは言えません。
:::

::: solution exr:henk-free-variables
$\Gamma$ または $\varphi$ で空いている変数 $x$ ごとに、新しい定数 $c_x$ を取得し、空いている各 $x$ を $c_x$ に置き換えて、$\psi$ の $\psi'$ を書き込みます。続いて$\Gamma' \models \varphi'$。 $\Gamma'$ を満たす大きな言語の構造は、代入補題により、代入 $s(x) = c_x^{\mathfrak{A}}$ の下で $\Gamma$ を満たすため、$s$ の下で $\varphi$ を満たし、したがって $\varphi'$ を満たします。より大きな言語は可算であるため、@thm:henk-completeness は、$\Gamma'$ の有限多数の $\gamma'_1, \dots, \gamma'_k$ から $\varphi'$ を導出します。 ${\to}\mathrm{I}$、$\vdash \gamma'_1 \to (\cdots \to (\gamma'_k \to \varphi') \cdots)$ による。各 $c_x$ を、導出のどこにも出現しない変数 $z_x$ (@lem:henk-new-constant) に置き換えます。次に、$x$ という用語を含む各 $z_x$ および ${\forall}\mathrm{E}$ の ${\forall}\mathrm{I}$ は、$\vdash \gamma_1 \to (\cdots \to \varphi)$ に戻ります。 $z_x$ は $x$ が空いていた場所でのみ使用されるため、$x$ という用語は代替可能です。最後に、${\to}\mathrm{E}$ と $\gamma_1, \dots, \gamma_k$ を組み合わせると、$\Gamma \vdash \varphi$ になります。
:::

::: solution exr:henk-henkin
各ステップで追加される文は最大 2 つであるため、$T_n$ は $d_k$ の有限多くを使用します。式 $\varphi$ も有限であるため、未使用の $d_k$ が存在します。 $T_n \cup \{\exists x \, \varphi\}$ が一貫している場合、@lem:henk-one-witness により $T_n \cup \{\exists x \, \varphi, \exists x \, \varphi \to \varphi[d_k/x]\}$ も一貫し、このセットは $\varphi[d_k/x]$ を導き出します。したがって、$T_{n + 1}$ は一貫しています。結合は、@thm:psc-lindenbaum のように一貫性があり、最大です。これはヘンキン理論です。つまり、文 $\exists x \, \varphi$ は $\sigma_n$ です。一部の$d_k$には$\varphi[d_k/x]$も追加されておりました。そうでない場合は、$\neg \exists x \, \varphi \in T^{*}$、次に $T^{*} \vdash \exists x \, \varphi \to \varphi[d_0/x]$。この変形例では、証人は事前に判決に結び付けられておらず、建設が始まる前に言語が固定されます。
:::

::: solution exr:henk-godel
$A$ を $i \geq 0$ の文 $\varphi(t_i, t_{i + 1})$ の集合とし、原子文を変数として命題式として読みます。 $A$ の有限サブセットは、充足可能な一部の $n$ の論理積にあり、したがって、@thm:psc-compactness により、代入 $v$ は $A$ のすべてを true にします。 $\mathfrak{A}$ にユニバース $\mathbb{N}$ を持たせ、$t_i$ は $i$ という名前を付け、$c = t_0$ は $0$ という名前を付け、$R^{\mathfrak{A}}$ には $v$ が $R(t_{i_1}, \dots, t_{i_m})$ を true にするタプル $(i_1, \dots, i_m)$ を持たせます。次に、$t_i$ の各アトミック センテンスは、$v$ が与える真理値を持ち、帰納法により、量化子のない各センテンスも同様になります。各 $i$ では、$\varphi(t_i, t_{i + 1})$ が true であるため、$i$ には、$\exists y$ および $\mathfrak{A} \models \sigma$ の証人として要素 $i + 1$ があります。
:::

::: solution exr:henk-hintikka
ユニバースを閉じた用語のセットとし、各用語に名前を付け、$R^{\mathfrak{A}}$ を $R(t_1, \dots, t_n) \in H$ のタプルのセットとします。接続詞と数量詞の数を帰納法で証明します: $\sigma \in H$ の場合は $\mathfrak{A} \models \sigma$、$\neg \sigma \in H$ の場合は $\mathfrak{A} \not\models \sigma$。各ケースでは、定義の 1 つの条件が使用されます。真実の補題は、@prop:henk-maximal-properties のパート 1、$\vdash$ の閉包、および $T^{*}$ が各文を決定するというパート 3 を使用します。ヒンティッカ集合にはどちらのプロパティもありません。そのため、その補題には $\sigma$ に対して 1 つの方向があり、$\neg \sigma$ に対して 1 つの方向があり、「if and Only if」はありません。
:::
