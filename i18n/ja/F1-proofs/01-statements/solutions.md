---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:stmt-statements
1. (a) ステートメント、偽。 (b) 声明ではありません。その真偽は $x$ によって決まります。 (c) ステートメントではなく、コマンドです。 (d) ステートメントは偽です: 素数は無限にあります。 (e) ステートメント、true: 10 は 5 の倍数です。
2. $x = 3$ の場合: $9 - 15 + 6 = 0$、これは正しいステートメントです。 $x = 4$ の場合: $16 - 20 + 6 = 2$ したがって、ステートメントは false です。
3. 例: 「2 より大きい各偶数は 2 つの素数の合計である」または「$p + 2$ も素数となるような素数 $p$ が無限に存在する」。
:::

::: answer chk:stmt-not-and-or
1. $p$ は F、$q$ は T です。つまり、$\neg p$ は T、$p \wedge q$ は F、$p \vee q$ は T、$\neg p \wedge \neg q$ は F です。
2. $2^4 = 16$ 行。最初の 3 つは T T T T、T T T F、T T F T、最後の 3 つは F F F F ($p, q, r, s$ の順) です。
3. 行 T T、T F、F T、F F の値は T、F、T、T です。
4. 「$1 \le x \le 2$」は$\neg(x < 1) \wedge \neg(x > 2)$です。ド・モルガンの法則による @sec:equivalence または $\wedge$ の表によると、その否定は $(x < 1) \vee (x > 2)$ です。
:::

::: answer chk:stmt-if-then
1. 「$3 < 2$ の場合、$3 = 5$」は、仮説が偽であるため、真です。 「$3 = 5$ の場合およびその場合に限り、$3 < 2$」は両方の部分が false であるため、true になります。
2. 「三角形が正三角形であれば、それは二等辺三角形です。」これは本当です。逆に、「三角形が二等辺であれば正三角形である」は誤りです。辺が 2、2、3 の三角形は二等辺であり、正三角形ではありません。
3. $p$ は false、$q$ は true。
4. いいえ、お約束は「デザートを食べたら完食」です。 「デザートがもらえる」という仮説は誤りであるため、約束は守られました。
:::

::: answer chk:stmt-equivalence
1. $x \le 0$ または $y \le 0$。
2. 対偶: 「整数が 5 で割り切れない場合、その整数は 5 で終わらない」。含意どおり、それは真実です。逆に言えば、「整数が 5 で割り切れる場合、その整数は 5 で終わります」。それは誤りです。10 は 5 で割り切れ、0 で終わります。
3. $\neg(p \vee \neg q) \equiv \neg p \wedge \neg\neg q \equiv \neg p \wedge q$、ド・モルガンの法則と二重否定による。
4. いいえ。$p$ が F、$q$ が T の行では、$p \Rightarrow q$ が T、$\neg p \Rightarrow \neg q$ が F です。
:::

::: answer chk:stmt-tautologies
1. トートロジー。最初の部分 $p \Rightarrow q$ は、$p$ が T で $q$ が F の場合にのみ false となり、その行では 2 番目の部分 $q \Rightarrow p$ が true になります。
2. 有効です。前提条件 $\neg p$ は、$p$ が F の場合にのみ真となり、$p \vee q$ は、$q$ が T の場合にのみ真となります。
3. モーダス・トーレンス。
4. ビールを飲む人（年齢を確認してください）と16歳の人（飲み物を確認してください）。ジュースを飲む人や25歳の人はルールを破ることはできません。
:::

::: answer chk:stmt-lean
1. 名前は`mp_example`です。仮説は、`p q : Prop` (2 つのステートメント)、`hp : p`、および `hpq : p → q` です。ステートメントは `q`、証明は `hpq hp` です。
2. ステートメント $p$ および $q$ の場合: $p \wedge q$ の場合は、$p$。記号では、$(p \wedge q) \Rightarrow p$。
3. $3 + 4$ は 7 と計算されるため、Lean は最初の行を受け入れます。2 行目は拒否されます。
:::

## 演習

::: solution exr:stmt-which-statements
1. ステートメント、true: $2^{10} = 1024$。
2. 声明ではなく、質問です。
3. ステートメント、偽: $91 = 7 \cdot 13$。
4. ステートメント、true: $x^2 \ge 0$、つまり $x^2 + 1 \ge 1$。
5. ステートメントではありません。文字 $x$ を含む開いた文です。
6. ステートメントではなく、コマンドです。
7. 声明。これはゴールドバッハの予想であり、その真実値は誰も知りません。
:::

::: solution exr:stmt-truth-tables
@sec:not-and-or の行の順序で最後の列を指定します。

1. F、T、F、F、どちらでもない。
2. T、T、F、T、どちらでもない。
3. T、T、T、T。トートロジー: $p$ が T の場合、内部含意 $q \Rightarrow p$ は T です。
4. F、F、F、F。矛盾: 2 番目の部分は行 T F でのみ true であり、最初の部分は false です。
5. T T T から F F F までの 3 文字: T、F、F、F、T、F、T、T、どちらでもない。
:::

::: solution exr:stmt-translate
1. $p \wedge q$。
2. $\neg p \vee \neg q$。$\neg(p \wedge q)$ と同等です。
3. $(p \wedge q) \Rightarrow r$。
4. $r \Rightarrow p$。
5. 「$B$ でない場合は $A$」は、「$B$ でない場合は、$A$」を意味します。ここで、$B$ は $\neg r$ であるため、式は $\neg\neg r \Rightarrow p$、つまり $r \Rightarrow p$ となります。項目4と同じです。
6. $(p \vee q) \wedge \neg(p \wedge q)$。
:::

::: solution exr:stmt-to-english
1. 電車は遅れていないのでバスに乗ります。
2. 電車が遅れたらバスに乗ります。
3. バスに乗らなくても電車は遅れません。
4. バスに乗ったら電車が遅れます。 （電車が遅れた場合のみバスに乗ります。）
5. 電車は遅れていませんし、バスにも乗りません。 （電車は遅れていませんし、バスにも乗りません。）
6. 私は電車が遅れた場合に限りバスに乗ります。

項目 2 と項目 3 は同じことを言っています。それらは含意であり、その対偶です。
:::

::: solution exr:stmt-negate
1. 12 は 3 で割り切れません。または、12 は 5 で割り切れません。(これは真実です)。
2. $x > 0$ と $x < 1$、つまり $0 < x < 1$。
3. 雨が降ったが、試合は中止されなかった。
4. 数が素数ではないか、偶数です。
5. $n$ は偶数、$n^2$ は奇数です。
:::

::: solution exr:stmt-converse-contrapositive
1. 逆: $n > 3$ の場合は、$n > 5$。対偶: $n \le 3$ の場合は、$n \le 5$。含意と対偶は真です。 $n = 4$ ではその逆は失敗します。
2. 逆: $n$ が 5 で割り切れる場合、$n$ は 10 で割り切れます。 対偶: $n$ が 5 で割り切れない場合、$n$ は 10 で割り切れません。 含意と対偶は真です。 $n = 5$ ではその逆は失敗します。
3. 逆: $n = 2$ の場合は、$n^2 = 4$。対偶: $n \ne 2$ の場合は、$n^2 \ne 4$。逆も真です。 @prop:contrapositive が予測するように、含意と対偶は両方とも $n = -2$ では失敗します。
:::

::: solution exr:stmt-lean-read
1. `t1` の場合、仮説はステートメント `p` および `q` と証明 `hp : p` および `hq : q` です。ステートメントは $p \wedge q$ です。$p$ と $q$ から $p \wedge q$ が得られます。 `t2` の場合、仮説はステートメント `p`、`q`、`r`、および `h : p ∧ q ∧ r` です。ステートメントは $r$: 記号では $(p \wedge (q \wedge r)) \Rightarrow r$ です。
2. `h` は `p ∧ (q ∧ r)` を証明するため、`h.2` は 2 番目の部分 `q ∧ r` を証明し、`h.2.2` はその 2 番目の部分 `r` を証明します。
3. Leanは最後の行を拒否します。マシン `hpq` は、`p` の証明を `q` の証明に変換しますが、ここでは `q` の証明を取得し、行は `p` を主張します。引数「$p \Rightarrow q$ と $q$ なので、$p$」は @pit:stmt-affirm-consequent の誤りであり、有効ではないため、証明は機能しません。 $10 - 3$ は 7 と計算されるため、`10 - 3 = 7` 行は受け入れられます。
:::

::: solution exr:stmt-laws-proof
1. $p \vee (p \wedge q)$ のテーブルは、$p$ の列と同じ T、T、F、F です。チェーンの場合、各行の $q \vee \neg q$ は T であるため、$p \wedge (q \vee \neg q)$ の各行の値は $p$ となり、$p \equiv p \wedge (q \vee \neg q)$ になります。それから
$$ \begin{aligned} p \vee (p \wedge q) &\equiv (p \wedge (q \vee \neg q)) \vee (p \wedge q) \\ &\equiv ((p \wedge q) \vee (p \wedge \neg q)) \vee (p \wedge q) && \text{first distributive law} \\ &\equiv (p \wedge q) \vee (p \wedge \neg q) && \text{commutative, associative, idempotent laws} \\ &\equiv p \wedge (q \vee \neg q) \equiv p && \text{first distributive law.} \end{aligned} $$
2. 両側にはテーブル T、T、T、F があります。@ex:stmt-negate-implication と 2 番目の分配法則 $\neg(p \Rightarrow q) \vee q \equiv (p \wedge \neg q) \vee q \equiv (p \vee q) \wedge (\neg q \vee q)$ によります。項目 1 と同様、$\neg q \vee q$ は各行で T であるため、これは $p \vee q$ と同等です。
3. 行 T T F、T F F、および F T F では、両側が正確に false になります。ここで、$r$ は false、$p$ または $q$ は true です。チェーン: @prop:implication-as-or による $(p \Rightarrow r) \wedge (q \Rightarrow r) \equiv (\neg p \vee r) \wedge (\neg q \vee r) \equiv (\neg p \wedge \neg q) \vee r \equiv \neg(p \vee q) \vee r \equiv (p \vee q) \Rightarrow r$、交換法則、ド モルガンの法則、そして再び @prop:implication-as-or を伴う 2 番目の分配法則。
4. 行 T T と F F では両側が正確に真です。チェーン: $\neg p \Leftrightarrow \neg q \equiv (\neg p \Rightarrow \neg q) \wedge (\neg q \Rightarrow \neg p) \equiv (q \Rightarrow p) \wedge (p \Rightarrow q) \equiv p \Leftrightarrow q$、@prop:stmt-iff-two-implications、@prop:contrapositive を 2 回、および交換法則。
:::

::: solution exr:stmt-second-distributive
1. T T T から F F F の行では、$q \wedge r$ は T、F、F、F、T、F、F、F です。したがって、$p \vee (q \wedge r)$ は T、T、T、T、T、F、F、F です。列 $p \vee q$ と $p \vee r$ は T、T、T、T、T、T、F、F および T、T、T、T、T、F、T、F であり、それらの論理積は T、 T、T、T、T、F、F、F。2 つの列は一致します。
2. ド・モルガンの法則によると、$\neg(p \vee (q \wedge r)) \equiv \neg p \wedge (\neg q \vee \neg r)$ および $\neg((p \vee q) \wedge (p \vee r)) \equiv (\neg p \wedge \neg q) \vee (\neg p \wedge \neg r)$。これら 2 つは、第一分配法則により、$p$、$q$、$r$ の代わりに $\neg p$、$\neg q$、$\neg r$ と等価になります。すべての行で否定が一致する 2 つの式はすべての行で一致するため、第 2 法則が成り立ちます。
3. $a = b = c = 1$ の場合: $a + bc = 2$ および $(a + b)(a + c) = 4$。一般に、$(a + b)(a + c) = a^2 + ab + ac + bc$ であるため、$a^2 + ab + ac = a$ のとき、つまり $a(a + b + c - 1) = 0$ のとき、および $a = 0$ または $a + b + c = 1$ のとき、等価性が正確に当てはまります。
:::

::: solution exr:stmt-xor
1. $p \oplus q$ は F、T、T、F、$p \Leftrightarrow q$ は T、F、F、T です。一方の列の各値は、もう一方の列の否定です。
2. 式 $p \oplus q$ は、$p$、$q$ のいずれかが T のときに正確に T になり、$\oplus\, r$ は、$r$ が T のときに正確に値を変更します。つまり、3 つの文字の奇数が T のときに、$(p \oplus q) \oplus r$ は正確に T になります。同じ引数が $p \oplus (q \oplus r)$ にも機能します。 T T T から F F F までの行では、両方の列が T、F、F、T、F、T、T、F です。
3. $p \oplus p$ は $p$ をそれ自体と比較するため、両方の行で F になります。次に、$p \oplus$ F は $p$ の値を持ち、$p \oplus$ T は $\neg p$ の値を持ちます。 $q$ が F の場合、$(p \oplus q) \oplus q$ は $p$ になります。 $q$ が T の場合、$\neg\neg p$、つまり $p$ になります。
4. $p$ が F の場合、両側は F になります。$p$ が T の場合、両側の値は $q \oplus r$ になります。したがって、$\wedge$ は $\oplus$ 上に分散されます。演算 $\vee$ はそうではありません。行 T T T では、$p \vee (q \oplus r)$ は T で、$(p \vee q) \oplus (p \vee r)$ は T $\oplus$ T、つまり F です。
:::

::: solution exr:stmt-implication-brackets
1. 行 F T F では、$(p \Rightarrow q) \Rightarrow r$ は T $\Rightarrow$ F (F) ですが、$p$ は F であるため、$p \Rightarrow (q \Rightarrow r)$ は T です。
2. $p \Rightarrow (q \Rightarrow r) \equiv \neg p \vee (\neg q \vee r) \equiv (\neg p \vee \neg q) \vee r \equiv \neg(p \wedge q) \vee r \equiv (p \wedge q) \Rightarrow r$、@prop:implication-as-or 2 回、結合法則、ド モルガンの法則、および @prop:implication-as-or。
3. $p \Rightarrow (q \wedge r) \equiv \neg p \vee (q \wedge r) \equiv (\neg p \vee q) \wedge (\neg p \vee r) \equiv (p \Rightarrow q) \wedge (p \Rightarrow r)$、第 2 分配法則により。
4. いいえ。行 T F F では、$(p \vee q) \Rightarrow r$ は F ですが、$(p \Rightarrow r) \vee (q \Rightarrow r)$ は F $\vee$ T、つまり T です。実際には $(p \Rightarrow r) \vee (q \Rightarrow r) \equiv \neg p \vee \neg q \vee r \equiv (p \wedge q) \Rightarrow r$ です。
:::

::: solution exr:stmt-valid-or-not
1. 有効です。前提 $\neg q$ は $q$ が F の場合にのみ成立し、$p \vee q$ は $p$ が T の場合にのみ成立します。
2. 有効です。連鎖ルールは最初の 2 つの前提から $p \Rightarrow r$ を与え、$\neg r$ を伴うモーダス トーレンは $\neg p$ を与えます。
3. 有効です。行によって $q$ が false になるとします。この場合、$p \Rightarrow q$ は $p$ が F の場合にのみ真となり、$\neg p \Rightarrow q$ は $\neg p$ が F、つまり $p$ が T の場合にのみ真となります。両方が成り立つことはできないため、両方の前提が真である各行では、$q$ が真となります。
4. 無効です。 $p$ が F、$q$ が T、$r$ が F である行では、$p$ が false、$q \Rightarrow r$ が false であるため、両方の前提条件が true になります。
5. 無効です。仮説 (@pit:stmt-deny-antecedent) を否定します。数字の 3 は 9 では割り切れませんが、3 で割り切れます。
:::

::: solution exr:stmt-count-tables
1. 4 つの行のそれぞれに T または F が割り当てられるため、最後の列は $2^4 = 16$ になります。
2. このリストの後の表には、最後の各列の式が示されています。この列には、行 T T、T F、F T、F F の値がリストされます。
3. $n$ 文字を含むテーブルには $2^n$ 行があり、各行には T または F が付けられるため、最後の列は $2^{2^n}$ になります。 $n = 3$ の場合は $2^8 = 256$ があり、$n = 5$ の場合は $2^{32} = 4\,294\,967\,296$ があります。

|コラム |式 |コラム |式 |
| --- | --- | --- | --- |
| T T T T | $p \vee \neg p$ | F T T T | $\neg(p \wedge q)$ |
| T T T F | $p \vee q$ | F T T F | $p \oplus q$ |
| T T F T | $q \Rightarrow p$ | F T F T | $\neg q$ |
| T T F F | $p$ | F T F F | $p \wedge \neg q$ |
| TF T T | $p \Rightarrow q$ | F F T T | $\neg p$ |
| TFTF| $q$ | F F T F | $\neg p \wedge q$ |
| T F F T | $p \Leftrightarrow q$ | F F F T | $\neg p \wedge \neg q$ |
| T F F F | $p \wedge q$ | F F F F | $p \wedge \neg p$ |
:::

::: solution exr:stmt-go-laws
1. `Equivalent("~(p & q)", "~p | ~q")` などの各呼び出しは、`true` を返します。パッケージ テストは、@prop:stmt-laws の法則に対して同じことを行います。
2. 9 つのペアのループにより、2 つの文字列 (たとえば、`"p -> (q | r)"` と `"(p -> q) | r"`) が構築され、`Equivalent` が呼び出されます。結合法則である $(\wedge, \wedge)$ と $(\vee, \vee)$、および $(\Rightarrow, \vee)$ の 3 つのペアが合格します。 $p \Rightarrow (q \vee r) \equiv \neg p \vee (q \vee r) \equiv (\neg p \vee q) \vee r \equiv (p \Rightarrow q) \vee r$ であるため、最後のものが当てはまります。
:::

::: solution exr:stmt-lean-change
```lean
example (p q : Prop) (h : p ∧ q) : p := h.1

example (p q r : Prop) (hpq : p → q) (hqr : q → r) (hp : p) : r := hqr (hpq hp)

example (p q r : Prop) (hpq : p → q) (hpr : p → r) : p → q ∧ r :=
  fun hp => ⟨hpq hp, hpr hp⟩
```

最初の行の `h.1` は、`h` ペアの最初の部分であり、`p` の証明です。 2 行目では、`hpq hp` は `q` の証明であり、マシン `hqr` はそれを `r` の証明に変換します。 3 行目では、ステートメントは含意であるため、証明は機械になります。 `p` の証明 `hp` が与えられると、`q` の証明である `hpq hp` と `r` の証明である `hpr hp` のペアが返されます。
:::

::: hint exr:stmt-dnf
T を含むテーブルの各行について、その行の T である文字の「および」と、F である文字の否定を形成します。この用語は、その行にのみ当てはまります。これらの用語の「または」には、指定された表があります。 T のないテーブルの場合は、$p \wedge \neg p$ を使用します。パート 2 では、式 $(p \wedge q) \vee (p \wedge r) \vee (q \wedge r)$ は、このメソッドで得られる式よりも短くなります。
:::

::: hint exr:stmt-complete-sets
選言正規形の各 $\vee$ を $A \vee B \equiv \neg(\neg A \wedge \neg B)$ に置き換え、各 $\wedge$ を $A \wedge B \equiv \neg(\neg A \vee \neg B)$ に置き換えます。 $\{\neg, \Rightarrow\}$ の場合は、$A \vee B \equiv \neg A \Rightarrow B$ を使用します。パート 3 では、式を段階的に構築します。すべての T の行の文字は T で、T である 2 つの部分の $\wedge$ と $\vee$ は T を与えます。したがって、$\wedge$ と $\vee$ のみを含む式には、$\neg p$ の表はありません。 T $\Rightarrow$ T は T であるため、同じ議論でパート 4 が解決されます。
:::

::: hint exr:stmt-nand
$\neg p \equiv p \uparrow p$、$p \wedge q \equiv (p \uparrow q) \uparrow (p \uparrow q)$、$p \vee q \equiv (p \uparrow p) \uparrow (q \uparrow q)$。パート 3 では、完全結合 $c$ は行 T T に F を与える必要があり、そうでない場合は、@exr:stmt-complete-sets のように、すべての数式はすべての T の行にある T になります。同様に、行 F F に T を与える必要があります。これにより、4 つのテーブルが残ります。2 つは $\uparrow$ と $\downarrow$、残りの 2 つは $\neg p$ と $\neg q$ で、1 つの文字で数式のみを構築します。
:::

::: hint exr:stmt-knights-knaves
各パズルで、$a$ true と $a$ false を試し、$a \Leftrightarrow S$ を true にする $b$ の値を見つけます。答えは次のとおりです。 (1) A は騎士、B は悪党です。 (2) A は悪党で、B は騎士です。 (3) 二人とも騎士です。パート 4 では、$k$ を「あなたは騎士です」、$\ell$ を「左の道は村に通じています」とし、「$k \Leftrightarrow \ell$ は本当ですか?」と尋ねます。質問が真の場合、騎士は「はい」と答え、偽の場合、騎士は「はい」と答えます。したがって、$k \Leftrightarrow (k \Leftrightarrow \ell)$ が true の場合、答えはまさに「はい」となり、この式は $\ell$ と同等になります。
:::
