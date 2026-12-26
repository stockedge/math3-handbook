---
title: 演習
---

::: exercise exr:bool-normal-forms {level=1}
各式の DNF と CNF を、表から 1 回、@alg:bool-cnf で 1 回検索します。

1. $p \to (q \wedge r)$
2. $\neg (p \to q) \vee r$
3. $(p \leftrightarrow q) \wedge \neg r$
:::

::: exercise exr:bool-complete-sets {level=1}
1. 機能的に完全なセットは、$\{\neg, \to\}$、$\{\vee, \to\}$、$\{\wedge, \bot, \neg\}$、$\{\leftrightarrow, \bot\}$ のうちどれですか?最後のものには、@exr:bool-iff-incomplete を使用します。
2. $f$ を定数ではない単調ブール関数としましょう。 @thm:bool-functional-completeness の式から負のリテラルを削除して、$f$ が $\wedge$ と $\vee$ のみの式の関数であることを証明します。
:::

::: exercise exr:bool-small-atoms {level=1}
1. $\mathcal{P}(\{1, 2, 3, 4\})$ の原子を見つけて、原子の結合として $\{1, 3, 4\}$ を書き込みます。
2. $a \vee b = \operatorname{lcm}(a, b)$、$a \wedge b = \gcd(a, b)$、$a' = 30/a$、$0 = 1$、$1 = 30$ の 30 の約数は、ブール代数を形成します。その原子と @thm:bool-finite-representation の同型を見つけます。
3. 12 の約数、gcd、lcm、$a' = 12/a$ がブール代数を形成しない理由を説明してください。
:::

::: exercise exr:bool-cnf-blowup {level=2}
1. `product` が @prop:bool-cnf-blowup の $\varphi_n$ に対して正確に $2^n$ 句を与えることを示します。
2. $\psi_n = (p_1 \vee q_1) \wedge \dots \wedge (p_n \vee q_n)$ にしましょう。 $\psi_n$ に相当する各 DNF に少なくとも $2^n$ の結合があることを証明します。 @prop:bool-cnf-blowup と双対性の証明を使用します。
:::

::: exercise exr:bool-iff-incomplete {level=2}
定数 $c_i \in \{0, 1\}$ を使用した $f(a) = c_0 + c_1 a_1 + \dots + c_n a_n$ モジュロ 2 の形式の場合、ブール関数アフィンを呼び出します。

1. $\neg p$、$p \leftrightarrow q$、$\bot$ の関数がアフィン関数であることを示します。
2. $\neg$、$\leftrightarrow$、$\bot$ の各式にアフィン関数があることを帰納法で証明します。
3. $p \wedge q$ はアフィンではないため、$\{\neg, \leftrightarrow, \bot\}$ は機能的に完全ではないと推測します。
:::

::: exercise exr:bool-finite-cofinite {level=2}
$B$ を、$A$ または $\mathbb{N} \setminus A$ が有限となるような $\mathbb{N}$ の部分集合 $A$ の集合とする。

1. $B$ が和集合、交差、補数の下で閉じているため、ブール代数であることを証明します。
2. $B$ の原子が集合 $\{n\}$ であり、ゼロ以外の各要素が原子の上にあることを証明します。
3. $B$ は可算であるため、どの集合 $X$ についても $\mathcal{P}(X)$ と同型ではないことを証明します。
:::

::: exercise exr:bool-ring {level=2}
@prop:bool-ringを証明してください。まず $a \oplus 0 = a$、$a \oplus a = 0$、$a \oplus b = (a \vee b) \wedge (a \wedge b)'$ を示します。 $\oplus$ の結合性については、$a_1 \wedge b_1 \wedge c_1$ と $a_1 \in \{a, a'\}$ などの 8 つの結合が、$a$、$b$、$c$ を含む有限ブール代数を形成することに注意してください。 @thm:bool-finite-representation により、べき乗集合で計算できるようになります。
:::

::: exercise exr:bool-dpll-hand {level=2}
$p \vee q \vee r$、$\neg p \vee q$、$\neg q \vee r$、$\neg r \vee p$、$\neg p \vee \neg q \vee \neg r$ 句に対して手動で @alg:bool-dpll を実行します。最初の句の最初のリテラルで分割します。探索木を描いて答えを出します。
:::

::: exercise exr:bool-ultrafilter-char {level=3}
1. @prop:bool-ultrafilter-char の条件 2 と 3 が適切なフィルターと同等であることを証明します。
2. 有限ブール代数の各限外フィルターが原子の主フィルターであることを証明します。
3. それぞれの適切なフィルターが限外フィルター内にある場合、適切なフィルター $F$ は、それを含む限外フィルターの共通部分であることを証明します。
:::

::: exercise exr:bool-tseitin {level=3}
@prop:bool-tseitinを証明してください。 $\varphi$ の変数に対する代入 $v$ の場合、部分式の帰納法により、ノードの節を満たす拡張 $w$ が 1 つだけ存在すること、つまり $w(x_\psi) = \overline{v}(\psi)$ が存在することを示します。次に、unit 句 $x_\varphi$ を見てください。
:::

::: exercise exr:bool-atomless {level=3}
$V = \{p_0, p_1, \dots\}$ にしましょう。 $\mathcal{L}_V$ には原子がないことを証明してください。 $[\varphi] \neq 0$ が与えられた場合、$\varphi$ には発生しない変数 $p$ を取得し、$[\varphi \wedge p]$ を $[\varphi]$ および 0 と比較します。
:::

::: exercise exr:bool-2sat {level=3}
2-CNF は、節に最大 2 つのリテラルを持つ CNF です。各節 $\ell_1 \vee \ell_2$ の辺 $\overline{\ell_1} \to \ell_2$ および $\overline{\ell_2} \to \ell_1$ を頂点とするリテラルを頂点とする有向グラフを作成します。句 $\ell$ を $\ell \vee \ell$ として扱います。

1. $\ell$ から $m$ へのパスがある場合、2-CNF を満たし、$\ell$ を true にする各割り当ては、$m$ を true にすることを示します。
2. 一部の $p$ に $p$ から $\neg p$ へのパスと $\neg p$ から $p$ へのパスがある場合、2-CNF は満たされないと推定します。
3. 逆を証明してください。そのような $p$ が存在しない場合は、変数を一度に 1 つ設定します。$\ell$ から $\overline{\ell}$ へのパスのないリテラル $\ell$ を選択し、$\ell$ から到達可能な各リテラルを true にして、繰り返します。 false になる節がないことを確認します。
4. $p \vee q$、$\neg p \vee q$、$p \vee \neg q$、$\neg p \vee \neg q$ でメソッドを実行します。
:::

::: exercise exr:bool-huntington {level=4 source=huntington1904}
E. V. ハンティントンの論理代数に対する最初の公準セットは @def:bool-algebra に近く、結合性は含まれていません。この演習では、@def:bool-algebra の 4 つの公理のペアと、証明では結合性を使用しなかった @prop:bool-laws の法則 1 ～ 4 から結合性を証明します。

1. 証明: $a \wedge x = a \wedge y$ と $a' \wedge x = a' \wedge y$ の場合、$x = y$。
2. $x = a \vee (b \vee c)$ と $y = (a \vee b) \vee c$ とします。 $a \wedge x = a = a \wedge y$ を表示します。
3. $a' \wedge x = a' \wedge (b \vee c) = a' \wedge y$ を表示します。 $x = y$ を締結し、双対性により $\wedge$ の結合性を取得します。
:::

::: exercise exr:bool-stone-ideals {level=4 source=stone1936}
M. H. ストーンは、ブール リングとその理想を研究しました。 $B$ を、@prop:bool-ring のように、リングとして見られるブール代数とします。

1. サブセット $I$ がリングのイデアル、つまり $0 \in I$、$a, b \in I$ の $a \vee b \in I$、および $b \leq a \in I$ が $b \in I$ を意味するとき、$a \in I$ および $b \in B$ の $ab \in I$ を含む $\oplus$ の下のサブグループであることを証明します。
2. $\{a' : a \in I\}$ がフィルターの場合、$I$ がそのような理想であること、および $B$ 以外の最大理想がウルトラフィルターに一致することを証明します。
3. @thm:bool-stone を最大限の理想に基づいて言い換えます。
:::

::: exercise exr:bool-shannon {level=4 source=shannon1938}
C.E. シャノンはブール代数によってスイッチの回路を説明しました。 2 つのスイッチを直列に接続すると、両方が閉じると電流が流れ、一方が閉じると 2 つが並列に接続されます。

1. 閉じた $= 1$ と開いた $= 0$ の値で、直列が $\wedge$ で、並列が $\vee$ であることを示します。
2. シャノンの展開を証明します。各ブール関数 $f$、$f(x, y) = (x \wedge f(1, y)) \vee (x' \wedge f(0, y))$ について、$y$ は他の引数を表します。
3. 回路は$(x \wedge y) \vee (x \wedge y') \vee (x' \wedge y)$です。 @prop:bool-laws の法則を使用して、同じことを行う 2 つのスイッチを備えた回路を見つけます。
:::

::: exercise exr:bool-quine {level=4 source=quine1952}
W. V. Quine は、ブール関数の最短 DNF を研究しました。 $f$ の含意は、リテラルと $\mu \models f$ の結合 $\mu$ であり、そのリテラルの適切なサブセットの結合が含意でない場合は素数です。

1. 全体で最も少ないリテラルを持つ $f$ の最短の DNF が主含意の論理和であることを証明します。
2. @fig:bool-dnf-from-table の多数決関数の主含意と最短の DNF を見つけます。
3. $(p \wedge q) \vee (\neg p \wedge r)$ の関数の主因数を見つけます。 $q \wedge r$ がその 1 つであり、最短の DNF にはそれが必要ないことを示します。
:::

::: exercise exr:bool-davis-putnam {level=4 source=davis1960}
M. Davis と H. Putnam の手順では、分割せずに変数を削除します。句のセット $S$ と変数 $p$ の場合、$p$ を含む句を $S_p$、$\neg p$ を含む句を $S_{\neg p}$、残りを $R$ とします。 $C \in S_p$ と $D \in S_{\neg p}$ の解決策は $(C \setminus \{p\}) \cup (D \setminus \{\neg p\})$ です。

1. $R$ とすべての解決要素が同時に満たされる場合に、$S$ が満たされることを証明してください。
2. このルールを @fig:bool-opening の 6 つの句に適用し、最初に $p$ を削除します。
3. ルールが句の数を 2 乗できることを示します。 M. Davis、G. Logemann、D. Loveland は、[@davis1962] を分割することでこれを置き換えました。分割に必要なメモリが少なくなる理由を説明します。
:::

::: exercise exr:bool-compute-dpll {level=2 compute=true}
Examples/F2/sat を使用するか、独自のソルバーを作成します。

1. DPLL が最大 12 個の変数を含む 1000 個のランダムな式の真理値表と一致することを確認します。
2. $P_n$ の DPLL の呼び出し数を $n \leq 8$ ごとにカウントし、@fig:bool-pigeonhole と比較します。
3. 分割リテラルの選択を変更し、$P_n$ と、節ごとに 3 つのリテラル、50 個の変数、213 個の節を含むランダム CNF に対する効果を測定します。
:::
