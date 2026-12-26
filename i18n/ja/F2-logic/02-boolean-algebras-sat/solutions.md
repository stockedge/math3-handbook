---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:bool-normal-forms
1. $p \wedge \neg q$ は両方の形式です (リテラルごとに 1 つの句、または 1 つの接続詞)。 $(p \vee q) \wedge \neg r$ は CNF にあります。 $\neg$ は論理和の前にあるため、$\neg (p \vee q)$ はどちらの形式でもありません。 $(p \wedge q) \vee r$はDNF中です。
2. 値 1 の行は DNF $(p \wedge q) \vee (\neg p \wedge \neg q)$ を示します。値 0 の行は $p = 1, q = 0$ と $p = 0, q = 1$ で、CNF $(\neg p \vee q) \wedge (p \vee \neg q)$ を与えます。
3. $3 \cdot 4 = 12$ 句。
:::

::: answer chk:bool-complete-sets
1. $p \to q \equiv \neg p \vee q \equiv \neg (p \wedge \neg q) = p \uparrow (q \uparrow q)$。
2. いいえ。帰納法により、$\vee$ と $\bot$ の各式は、各変数の値が 0 の場合には値 0 を持ちます。そのため、$\neg p$ にはそのような式はありません。
3. いいえ: $0 \to 0 = 1$ ですが、$1 \to 0 = 0$ ですが、$(0, 0) \leq (1, 0)$ です。
:::

::: answer chk:bool-algebras
1. $\{1, 2\} \cap \{1\} = \{1\}$、および$\{1\} \oplus \{1, 2\} = \{2\}$。
2. $a \wedge (a' \vee b) = (a \wedge a') \vee (a \wedge b) = 0 \vee (a \wedge b) = a \wedge b$。
3. はい、$p \wedge q \models p \vee q$ 以来です。いいえ、割り当て $p = 1$ なので、$q = 0$ は $q$ ではなく、$p$ を満たします。
:::

::: answer chk:bool-atoms
1. @thm:bool-finite-representation による 8 と 16 のみ: 数値は 2 の累乗です。
2. $\{a, c\} = \{a\} \vee \{c\}$。
3. はい。 $a \in A$ および $a \in C$ のときは $a \in A \cap C$ なので、$\cap$ が保持され、$a \notin A$ のときは $a \in A'$ から補数が保持されます。
:::

::: answer chk:bool-ultrafilters
1. 3 つ: $a$ を含むセット、$b$ を含むセット、および $c$ を含むセット。
2. $\{a, b\}$の主要なフィルターなのでフィルターです。これは限外フィルターではありません。$\{a\}$ も $\{b, c\}$ も含まれていません。
3. 代入が満たす式のクラス。アトム $[p \wedge \neg q]$ が含まれています。
:::

::: answer chk:bool-sat
1. $\neg p \vee q$、$\neg p \vee \neg q$、$r$はホルンです。 $p \vee q$ には 2 つの正のリテラルがあります。
2. $p$、次に $q$ とマークします。 $s$ のルールには $r$ が必要ですが、マークされることはありません。目標 $\neg p \vee \neg q$ には両方の変数がマークされているため、答えは「不満足」です。
3. $\neg x \vee a \vee b$、$x \vee \neg a$、$x \vee \neg b$。
:::

::: answer chk:bool-dpll
1. $\{r, \ \neg q \vee \neg r\}$。
2. $p$ のみ: 正方向のみで発生し、$q$ と $r$ は両方の符号で発生します。
3. 第 1 種の条項は 3 つあり、各ハトに 1 つずつ、2 つの穴のそれぞれに 3 ペアのハトがあるため、$3 + 6 = 9$ 条項になります。
:::

## 演習

::: solution exr:bool-normal-forms
1. $p = 1$ および $q \wedge r = 0$ の場合、テーブルの値は正確に 0 になります。 DNF: $\neg p \vee (q \wedge r)$。書き換えによるCNF：$\neg p \vee (q \wedge r)$は$(\neg p \vee q) \wedge (\neg p \vee r)$に配布されます。
2. $\neg (p \to q)$ は $p \wedge \neg q$ に書き換えられるため、DNF は $(p \wedge \neg q) \vee r$、CNF は $(p \vee r) \wedge (\neg q \vee r)$ になります。
3. CNF は $(\neg p \vee q) \wedge (p \vee \neg q) \wedge \neg r$、DNF は $(p \wedge q \wedge \neg r) \vee (\neg p \wedge \neg q \wedge \neg r)$ です。テーブル方式では同じ DNF が得られます。これにより、値 0 を持つ行ごとに 1 つずつ、6 つの句を含む CNF が得られますが、法律によりこれらの句はこれら 3 つに減らされます。
:::

::: solution exr:bool-complete-sets
1. $\psi \vee \chi \equiv \neg \psi \to \chi$ と $\{\neg, \vee\}$ が完了しているため、$\{\neg, \to\}$ も完了しています。 @prop:bool-monotone-incomplete によると、$\{\vee, \to\}$ は違います。 $\{\neg, \wedge\}$ が含まれているため、$\{\wedge, \bot, \neg\}$ は完成です。 $\{\leftrightarrow, \bot\}$ はそうではありません。その式には @exr:bool-iff-incomplete によるアフィン関数が含まれています。
2. $f$は定数1ではなく単調なので$f(0, \dots, 0) = 0$。 $a$ と $f(a) = 1$ のそれぞれについて、$\nu_a$ を $p_i$ と $a_i = 1$ の結合とします。 $a \neq (0, \dots, 0)$ なので空ではありません。 $\delta$ を $\nu_a$ の論理和とします。 $f(b) = 1$ の場合、$b$ は $\nu_b$ を満たします。 $b$ が $\nu_a$ を満たす場合は、$b \geq a$、つまり $f(b) \geq f(a) = 1$ になります。したがって、$\delta$ には $f$ という関数があります。
:::

::: solution exr:bool-small-atoms
1. 原子は、$\{1\}$、$\{2\}$、$\{3\}$、$\{4\}$、および $\{1, 3, 4\} = \{1\} \vee \{3\} \vee \{4\}$ です。
2. 順序は割り算であるため、原子は 1 とそれ自体以外に約数のない約数 (2、3、5) になります。同型写像により、$d$ を分割する $\{2, 3, 5\}$ 内の素数のセットに約数 $d$ が送信されます。
3. 要素 2 には補数がありません。$\gcd(2, b) = 1$ と $\operatorname{lcm}(2, b) = 12$ には、奇数の $4 \mid b$ と $b$ が必要です。また、12 には約数が 6 つあり、これは 2 の累乗ではありません。
:::

::: solution exr:bool-cnf-blowup
1. $n$ の誘導により。 $n = 1$ の場合、`product` は使用されず、$p_1 \wedge q_1$ は 2 つの句を与えます。 $\varphi_n$ の CNF は、$2^{n-1}$ 句と $p_n$ および $q_n$ の 2 つの句を含む $\varphi_{n-1}$ の CNF の積であるため、$2^n$ 句があります。
2. $\neg \psi_n$ は、$\varphi_n$ の各変数をその否定で置き換えたものである $(\neg p_1 \wedge \neg q_1) \vee \dots \vee (\neg p_n \wedge \neg q_n)$ と同等です。 $\delta$ が $k$ 結合を持つ $\psi_n$ の DNF である場合、ド モルガンの法則により、$\neg \delta$ は $k$ 節を持つ $\neg \psi_n$ の CNF に変わります。 $p_i$ を $\neg p_i$ に、$q_i$ を $\neg q_i$ に置き換え、二重否定を削除すると、$k$ 句 (@prop:plf-substitution) を含む $\varphi_n$ の CNF が得られます。ということで$k \geq 2^n$。
:::

::: solution exr:bool-iff-incomplete
1. $\neg a = 1 + a$、$(a \leftrightarrow b) = 1 + a + b$、$\bot = 0$、モジュロ 2。
2. 変数はアフィンです。 $\psi$ と $\chi$ にアフィン関数 $g$ と $h$ がある場合、$\neg \psi$ には $1 + g$ があり、$\psi \leftrightarrow \chi$ には $1 + g + h$ があり、どちらもアフィン関数になります。
3. すべての $a, b$ の $ab = c_0 + c_1 a + c_2 b$ モジュロ 2 の場合、$a = b = 0$ は $c_0 = 0$ を与え、$a = 1, b = 0$ は $c_1 = 0$ を与え、$a = 0, b = 1$ は $c_2 = 0$ を与えます。ただし、$a = b = 1$ は $1 = 0$ になります。
:::

::: solution exr:bool-finite-cofinite
1. $A$ と $C$ が有限の場合、$A \cup C$ は有限です。 $A$ が有限の場合、$A \cup C \supseteq A$ は有限です。補数は有限と有限を交換します。交差点はド・モルガンの法則に従います。
2. セット $\{n\}$ には、その下に $\varnothing$ とそれ自体のみが含まれます。ゼロ以外の $A$ には、いくつかの $n$ が含まれ、その後 $\{n\} \leq A$ が含まれます。したがって、ゼロ以外の各要素はアトムの上にあり、2 つの要素からなるセットはアトムではありません。
3. $\mathbb{N}$ の有限部分集合は可算集合を形成し (F1、第 10 章)、それらの補数も同様です。 $B$ は無限です。 $X$ が有限であれば、$\mathcal{P}(X)$ も有限です。 $X$ が無限の場合、可算無限のサブセット $N$ が含まれ、$\mathcal{P}(X) \supseteq \mathcal{P}(N)$ は @thm:cantor-power-set によって不可算になります。
:::

::: solution exr:bool-ring
$a \oplus 0 = (a \wedge 1) \vee (a' \wedge 0) = a$、および$a \oplus a = (a \wedge a') \vee (a' \wedge a) = 0$。 $a \wedge a'$と$b \wedge b'$を配布して削除した後の$(a \vee b) \wedge (a \wedge b)' = (a \vee b) \wedge (a' \vee b') = (a \wedge b') \vee (b \wedge a')$も。和はその形式上可換であり、$\cdot$ は可換かつ結合的であり、$1 \cdot a = a$、$aa = a$ は @prop:bool-laws です。 $\oplus$ の結合性と分配法則 $a(b \oplus c) = ab \oplus ac$ については、べき集合で計算します。要素が 3 つのセットの奇数にある場合は、まさに $A \oplus (C \oplus D)$ にあり、同じことが $(A \oplus C) \oplus D$ にも当てはまります。また、$A \cap (C \oplus D)$ と $(A \cap C) \oplus (A \cap D)$ の両方には、$C$ と $D$ のいずれかに正確に存在する $A$ の要素が含まれています。 $a$のマイナスは$a$そのものです。

逆に、$aa = a$ のリングでは、$1 + 1 = (1 + 1)^2 = 1 + 1 + 1 + 1$ は $1 + 1 = 0$ を与え、$(a + b)^2 = a + b$ は $ab + ba = 0$ を与えるため、$ab = ba$ になります。したがって、それぞれの公理は計算になります。たとえば、$a \vee a' = a + (1 + a) + a(1 + a) = 1 + a + a = 1$、$a \wedge a' = a(1 + a) = a + a = 0$。
:::

::: solution exr:bool-dpll-hand
どの節も単位ではなく、どのリテラルも純粋ではありません。 $p$ で分割します。 $p$ が true の場合、句は $q$、$\neg q \vee r$、および $\neg q \vee \neg r$ になります。ユニット伝播セット $q$、その後 $r$ と $\neg r$ がユニットとなり、ブランチが閉じます。 $p$ が false の場合: 句は $q \vee r$、$\neg q \vee r$、および $\neg r$ になります。ユニット伝播は $r$ を false に設定し、$q$ と $\neg q$ がユニットになり、ブランチが閉じます。木には根と 2 つの葉があり、両方とも閉じているため、条項は満たされません。理由: ルール $p \to q \to r \to p$ では 3 つの値が等しくなり、最初の句ですべて 0 が除外され、最後の句ですべて 1 が除外されます。
:::

::: solution exr:bool-ultrafilter-char
1. 2 と仮定し、$a \vee b \in U$ を $a \notin U$ とします。次に、$a' \in U$、したがって $a' \wedge (a \vee b) = a' \wedge b \in U$、そして $b \geq a' \wedge b$ は $U$ にあります。 3. $a \vee a' = 1 \in U$、$a \in U$、または $a' \in U$ 以降と仮定します。
2. $U$ を、$U$ のすべての要素を満たした有限の $B$ および $u$ の限外フィルターとします。次に、$u \in U$、したがって $u \neq 0$、そして $U$ が $u$ の主要なフィルターになります。 $0 \neq b < u$ の場合は、$b \notin U$、つまり $b' \in U$ と $u \leq b'$、つまり $b \leq u \wedge b' = 0$ になります。つまり、$u$ は原子です。
3. $F$ を含む各限外フィルターには $F$ が含まれるため、$F$ は交差部分にあります。 $b \notin F$ の場合、$F$ と $b'$ によって生成されたフィルターは適切です。そうでない場合は、一部の $u \in F$ に対して $u \wedge b' = 0$、つまり $u \leq b$ と $b \in F$ になります。それは、$U$、および$b' \in U$以降の$b \notin U$の限外フィルターにあります。
:::

::: solution exr:bool-tseitin
各ノードは最大 3 つのリテラルからなる最大 4 つの句を提供し、ルートが 1 つ追加するため、最大で $4m + 1$ 句が存在します。 $v$ を $\operatorname{var}(\varphi)$ に対する割り当てとします。ノード $\psi$ の句は、その部分を変数に置き換えた $x_\psi \leftrightarrow \psi$ となります。したがって、$w(x_\psi)$ が各部分の値に適用される接続詞の真理関数である場合、$v$ を拡張する $w$ はそれらを正確に満たします。部分式の帰納法により、葉から順に、$w$ は、各 $\psi$ の $w(x_\psi) = \overline{v}(\psi)$ のときにノードのすべての節を正確に満たします。したがって、そのような $w$ は 1 つだけ存在し、$\overline{v}(\varphi) = 1$ のときに単位節 $x_\varphi$ を正確に満たします。したがって、$\varphi$ を満たす $v$ は、ある方法で $T(\varphi)$ を満たす割り当てに拡張され、そのような割り当ては、$\overline{v}(\varphi) = w(x_\varphi) = 1$ を伴う $v$ に制限されます。
:::

::: solution exr:bool-atomless
$[\varphi] \neq 0$ とすると、一部の $v$ は $\varphi$ を満たし、$p$ は $\varphi$ にない変数になります。 $p$ の $v$ を変更して、$v_1(p) = 1$ で $v_1$、$v_0(p) = 0$ で $v_0$ を取得します。両方とも $\varphi$ から @prop:plf-coincidence を満たします。次に、$[\varphi \wedge p] \leq [\varphi]$、$v_1$ は $\varphi \wedge p$ を満たすので 0 ではありません。また、$v_0$ は $\varphi$ を満たし、$\varphi \wedge p$ を満たさないため、$[\varphi]$ ではありません。したがって、$[\varphi]$ は原子ではありません。
:::

::: solution exr:bool-2sat
1. エッジ $\overline{\ell_1} \to \ell_2$ は文節 $\ell_1 \vee \ell_2$ から来ています。文節を満たし、$\overline{\ell_1}$ を真にする割り当ては、$\ell_2$ を真にします。パスを端から端までたどってください。
2. 満足のいく割り当てでは、$p$ または $\neg p$ が true になり、パート 1 によってもう一方も true になりますが、これは不可能です。
3. グラフには対称性があります。エッジ $\ell \to m$ にはエッジ $\overline{m} \to \overline{\ell}$ が付属しているため、$\ell$ から $m$ へのパスは $\overline{m}$ から $\overline{\ell}$ へのパスになります。各 $p$ で $p \leadsto \neg p$ と $\neg p \leadsto p$ の少なくとも 1 つが失敗した場合は、$\overline{\ell}$ へのパスのないリテラル $\ell$ を選択します。 $\ell$ から到達可能なリテラルのセット $R$ には、ペア $m, \overline{m}$ が含まれていません。パス $\ell \leadsto m$ と $\ell \leadsto \overline{m}$ は、対称性により $m \leadsto \overline{\ell}$ を与えるため、$\ell \leadsto \overline{\ell}$ になります。 $R$ のリテラルを true にします。 $m_1$ が false にされた文節 $m_1 \vee m_2$ には、$\overline{m_1} \in R$ とエッジ $\overline{m_1} \to m_2$ があるため、$m_2 \in R$ は true になります。満たされた句と設定された変数を削除します。残りのグラフは同じプロパティを持つサブグラフであり、繰り返します。
4. エッジには、$\neg p \to q$、$q \to p$ ($p \vee \neg q$ から)、$p \to \neg q$ ($\neg p \vee \neg q$ から)、および $\neg q \to \neg p$ ($\neg p \vee q$ から) が含まれます。つまり、$p \to \neg q \to \neg p$ と $\neg p \to q \to p$: 満足できません。
:::

::: solution exr:bool-huntington
1. $x = x \wedge (a \vee a') = (x \wedge a) \vee (x \wedge a') = (y \wedge a) \vee (y \wedge a') = y$。
2. @prop:bool-lawsの吸収則3による$a \wedge x = a \wedge (a \vee (b \vee c)) = a$。そして$a \wedge y = (a \wedge (a \vee b)) \vee (a \wedge c) = a \vee (a \wedge c) = a$。
3. $a' \wedge x = (a' \wedge a) \vee (a' \wedge (b \vee c)) = a' \wedge (b \vee c)$。そして$a' \wedge (a \vee b) = (a' \wedge a) \vee (a' \wedge b) = a' \wedge b$なので$a' \wedge y = (a' \wedge b) \vee (a' \wedge c) = a' \wedge (b \vee c)$。パート 1、$x = y$ による。二重証明により $a \wedge (b \wedge c) = (a \wedge b) \wedge c$ が得られます。
:::

::: solution exr:bool-stone-ideals
1. $aa = a$、$a \vee b = a \oplus b \oplus ab$、$b \leq a$ のリングでは、$b = ab$ を意味します。したがって、理想には $a, b \in I$ の場合は $a \vee b$、$b \leq a \in I$ の場合は $b = ba$ が含まれます。逆に、3 つのプロパティを含むセットには、$ab \leq a$、$a \oplus b \leq a \vee b$、および $-a = a$ が含まれます。
2. 補数は $\leq$ を反転し、$\vee$ と $\wedge$ (@prop:bool-laws) を入れ替えます。そのため、フィルターが適切な場合、$I$ の 3 つのプロパティは、$\{a' : a \in I\}$ および $I \neq B$ のフィルターの 3 つのプロパティになります。マップは $\subseteq$ を維持するため、最大の適切な理想は最大の適切なフィルターと一致します。
3. $a$ を含まない最大イデアルのセットであるマップ $a \mapsto$ は、最大イデアルのセットのべき乗集合への単射準同型です。
:::

::: solution exr:bool-shannon
1. 両方のスイッチが閉じている場合、シリーズは通過します。$1$ は、両方が 1 の場合、つまり $\wedge$ の表です。そのうちの 1 つ ($\vee$ のテーブル) が閉じられている場合、パラレル パスが実行されます。
2. $x = 1$ の場合は右側が $f(1, y) \vee 0 = f(1, y)$、$x = 0$ の場合は $0 \vee f(0, y)$ になります。
3. $(x \wedge y) \vee (x \wedge y') = x \wedge (y \vee y') = x$、および $x \vee (x' \wedge y) = (x \vee x') \wedge (x \vee y) = x \vee y$: 並列の 2 つのスイッチ。
:::

::: solution exr:bool-quine
1. 最短の DNF 内の論理積 $\mu$ が素数でない場合は、そのリテラルの一部で構成される短い暗黙の $\nu$ に置き換えます。新しい論理和は依然として $f$ を暗示しており、$\mu \models \nu$ 以降の古い論理和によって暗黙に示されているため、リテラルが少ない $f$ の DNF であり、矛盾しています。
2. 主な意味は $p \wedge q$、$p \wedge r$、$q \wedge r$ です。それぞれ 2 つの 1 が強制法され、単一のリテラルが多数を意味することはありません。最短の DNF は $(p \wedge q) \vee (p \wedge r) \vee (q \wedge r)$ であり、3 つのどれも省略できません。
3. 主な意味は、$p \wedge q$、$\neg p \wedge r$、および $q \wedge r$ です。最後のものは、$q = r = 1$ が $p = 1$ に対して $q$ を、$p = 0$ に対して $r$ を提供し、$q$ も $r$ もそれ自体では提供しないため、関数を暗示します。これは必要ありません。$(p \wedge q) \vee (\neg p \wedge r)$ はすでに関数の DNF です。
:::

::: solution exr:bool-davis-putnam
1. $w$ が $S$ を満たす場合、$R$ を満たし、$C$ と $D$ の解決策の場合、$w(p) = 1$ と $w$ が $D \setminus \{\neg p\}$ を満たすか、$w(p) = 0$ と $w$ が $C \setminus \{p\}$ を満たします。逆に、$w$ が $R$ と解決案を満たすようにします。 $w$ が各 $C \in S_p$ の $C \setminus \{p\}$ を満たす場合、$p$ を false に設定します。その場合、各 $D \in S_{\neg p}$ は満たされます。それ以外の場合、一部の $C \setminus \{p\}$ は false になり、それを解決するたびに、各 $D \in S_{\neg p}$ に対して $D \setminus \{\neg p\}$ が true になります。 $p$をtrueに設定します。
2. $S_p = \{p \vee q\}$と$S_{\neg p} = \{\neg p \vee r, \ \neg p \vee \neg r\}$。解決策は $q \vee r$ と $q \vee \neg r$ で、$R$ を使用すると、$q, r, s$ に 5 つの条項が得られます。 $q$ などを続けます。セットは満足なままです。
3. $S_p$ の $k$ 句と $S_{\neg p}$ の $k$ を使用すると、ルールは $2k$ 句から $k^2$ の解決を行います。分割では現在のブランチのみが保持されます。各 $S|_\ell$ は $S$ 以下で、再帰の深さは最大でも変数の数です。
:::

::: solution exr:bool-compute-dpll
1. Examples/F2/sat のテスト `TestDPLLAgreesWithTable` はこれを行います。それは通ります。
2. カウントは、@fig:bool-pigeonhole と同様に、1、3、11、47、239、1439、10079、および 80639 です。
3. $P_n$ では、@sec:bool-dpll で引用した Haken の結果により、分割の各次数は指数関数的な時間を与えます。 50 個の変数に 213 個の句があるランダムな CNF では、リテラルの選択によって呼び出しの数が変わります。共通ルールは、最も短い句で最も頻繁に出現するリテラルを受け取ります。数値はランダムな入力によって異なります。
:::
