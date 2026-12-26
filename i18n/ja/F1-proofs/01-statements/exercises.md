---
title: 演習
---

::: exercise exr:stmt-which-statements {level=1}
次の文のうち、ステートメントであるものはどれですか?各ステートメントの真理値を与えてください。

1. $2^{10} > 1000$。
2. 91は素数ですか?
3. 91は素数です。
4. 各実数 $x$ に対する $x^2 + 1 > 0$。
5. $x^2 + 1 = 0$。
6. 両辺に5を足します。
7. 2 より大きい偶数は 2 つの素数の合計です。
:::

::: exercise exr:stmt-truth-tables {level=1}
各式の真理値表を書きます。どの公式がトートロジーで、どの公式が矛盾しているかを言ってください。

1. $p \wedge \neg q$。
2. $\neg(p \vee q) \vee p$。
3. $p \Rightarrow (q \Rightarrow p)$。
4. $(p \Rightarrow q) \wedge (p \wedge \neg q)$。
5. $(p \Rightarrow q) \wedge (q \Rightarrow r)$。
:::

::: exercise exr:stmt-translate {level=1}
実数 $x$ および $y$ の場合、$p$ を「$x > 0$」、$q$ を「$y > 0$」、$r$ を「$xy > 0$」とします。各文を式として書きます。

1. $x$ と $y$ は両方とも正です。
2. $x$ と $y$ の少なくとも 1 つが正ではありません。
3. $x$ と $y$ が正の場合、$xy$ は正になります。
4. $xy$ は、$x$ が正の場合にのみ正になります。
5. $xy$ が正でない限り、$x$ は正です。
6. $x$ は正、または $y$ は正ですが、両方ではありません。
:::

::: exercise exr:stmt-to-english {level=1}
$p$ を「電車が遅れています」、$q$ を「バスに乗ります」とします。各式を平易な英語の文として書きます。

1. $\neg p \wedge q$。
2. $p \Rightarrow q$。
3. $\neg q \Rightarrow \neg p$。
4. $q \Rightarrow p$。
5. $\neg(p \vee q)$。
6. $p \Leftrightarrow q$。

次の式のうち、同じことが言えるのはどれですか?
:::

::: exercise exr:stmt-negate {level=1}
「それは本当ではない」という言葉を使わずに、各ステートメントの否定を書きます。ド・モルガンの法則と@ex:stmt-negate-implicationを使用します。

1. 12は3でも5でも割り切れます。
2. $x \le 0$ または $x \ge 1$。
3. 雨が降った場合、試合は中止されます。
4. 数は素数と奇数です。
5. $n$ が偶数の場合、$n^2$ も偶数になります。
:::

::: exercise exr:stmt-converse-contrapositive {level=1}
整数 $n$ に関する各含意について、その逆と対偶を書きます。各整数 $n$ に対して 3 つのステートメントのうちどれが true であるかを判断し、それぞれの false を示す $n$ の値を与えます。

1. $n > 5$の場合は$n > 3$。
2. $n$ が 10 で割り切れる場合、$n$ は 5 で割り切れます。
3. $n^2 = 4$の場合は$n = 2$。
:::

::: exercise exr:stmt-lean-read {level=1 lean=true}
以下にLeanの 4 行を示します。

```lean
theorem t1 (p q : Prop) (hp : p) (hq : q) : p ∧ q := ⟨hp, hq⟩
theorem t2 (p q r : Prop) (h : p ∧ q ∧ r) : r := h.2.2
example : 10 - 3 = 7 := rfl
example (p q : Prop) (hq : q) (hpq : p → q) : p := hpq hq
```

1. `t1` と `t2` については、仮説に名前を付け、その記述を本書の記号に記述します。
2. Lean は `p ∧ q ∧ r` を `p ∧ (q ∧ r)` と読みます。 `h.2.2` が `r` の証明となる理由を説明してください。
3. Leanは 4 行のうち 1 行を拒否します。どれですか、そしてなぜですか? @sec:tautologiesのどのエラーになりますか？
:::

::: exercise exr:stmt-laws-proof {level=2}
各等価性を 2 回証明します。1 回目は真理値表によって、もう 1 回目は @sec:equivalence の法則の連鎖によって証明します。

1. $p \vee (p \wedge q) \equiv p$。 (チェーンの場合は、先に$p \equiv p \wedge (q \vee \neg q)$を表示してください。)
2. $\neg(p \Rightarrow q) \vee q \equiv p \vee q$。
3. $(p \Rightarrow r) \wedge (q \Rightarrow r) \equiv (p \vee q) \Rightarrow r$。
4. $p \Leftrightarrow q \equiv \neg p \Leftrightarrow \neg q$。
:::

::: exercise exr:stmt-second-distributive {level=2}
1. 第 2 分配法則 $p \vee (q \wedge r) \equiv (p \vee q) \wedge (p \vee r)$ を証明する 8 行の真理値表を書きます。
2. ド・モルガンの法則によって、最初の法則から 2 番目の法則を導き出します。両側を否定し、各文字をその否定で置き換えます。
3. $a + bc \ne (a + b)(a + c)$ で実数 $a$、$b$、$c$ を求め、$a$、$b$、$c$ で等しい条件を求めます。
:::

::: exercise exr:stmt-xor {level=2}
@ex:stmt-xor-table の排他的論理和には $p \oplus q$ と書き込みます。これは、$p$ と $q$ のいずれかが true の場合に true になります。

1. $p \oplus q \equiv \neg(p \Leftrightarrow q)$ を証明してください。
2. $(p \oplus q) \oplus r \equiv p \oplus (q \oplus r)$ を証明してください。この式が正しいのはいつですか?
3. $p \oplus p$ が矛盾しており、$(p \oplus q) \oplus q \equiv p$ であることを示します。
4. $\wedge$ が $\oplus$: $p \wedge (q \oplus r) \equiv (p \wedge q) \oplus (p \wedge r)$ 上に分散していることを示します。 $\vee$ は $\oplus$ 上で配布されますか?
:::

::: exercise exr:stmt-implication-brackets {level=2}
1. $(p \Rightarrow q) \Rightarrow r$ と $p \Rightarrow (q \Rightarrow r)$ が論理的に等価ではないことを示します。したがって、矢印の連鎖の中の括弧が重要です。
2. $p \Rightarrow (q \Rightarrow r) \equiv (p \wedge q) \Rightarrow r$ を証明してください。
3. $p \Rightarrow (q \wedge r) \equiv (p \Rightarrow q) \wedge (p \Rightarrow r)$ を証明してください。
4. $(p \vee q) \Rightarrow r$ は $(p \Rightarrow r) \vee (q \Rightarrow r)$ と同等ですか?
:::

::: exercise exr:stmt-valid-or-not {level=2}
各引数が有効かどうかを判断します。有効な引数については、使用する @prop:stmt-argument-forms の形式に名前を付けるか、テーブルを指定します。無効な引数については、それを示す表の行を指定してください。

1. $p \vee q$ と $\neg q$ なので、$p$。
2. $p \Rightarrow q$、$q \Rightarrow r$、$\neg r$、つまり $\neg p$。
3. $p \Rightarrow q$ と $\neg p \Rightarrow q$ なので、$q$。
4. $p \Rightarrow q$ と $p \Rightarrow r$ なので、$q \Rightarrow r$。
5. 数字が 9 で割り切れる場合は、3 で割り切れます。数字は 9 で割り切れないため、3 で割り切れません。
:::

::: exercise exr:stmt-count-tables {level=2}
1. 文字 $p$ および $q$ を持つ真理値表の最後の列は、4 つの値 T または F のリストです。最後の列はいくつありますか?
2. 考えられる最後の列ごとに、この表を使用して式を与えます。 (そのうちのいくつかはこの章に記載されています。)
3. $n$ 文字を含む真理値表には、異なる最後の列がいくつありますか? $n = 3$ と $n = 5$ の数値を計算します。
:::

::: exercise exr:stmt-go-laws {level=2 compute=true}
@sec:not-and-or の Go パッケージ `truthtable` を使用します。その関数 `Equivalent` は、`~ & | -> <->` で記述された 2 つの式が論理的に同等であるかどうかをテストします。

1. @prop:stmt-laws と @exr:stmt-laws-proof の法則をテストしてください。
2. $c_1$ と $c_2$ を $\wedge$、$\vee$、$\Rightarrow$ の間の接続詞とします。 9 つのペアのそれぞれについて、$p \mathbin{c_1} (q \mathbin{c_2} r) \equiv (p \mathbin{c_1} q) \mathbin{c_2} r$ かどうかをテストするプログラムを作成します。この章の法則に適合する各ペアについて説明します。
:::

::: exercise exr:stmt-lean-change {level=2 lean=true}
@sec:lean のスタイルで、ステートメントごとに 1 行の Lean を記述します。 `h.1`、`h.2`、山括弧、およびプルーフを入力として受け取るマシンを使用します。

1. ステートメント $p$ および $q$ の場合: $p \wedge q$ の場合は、$p$。
2. 連鎖ルール: `hpq : p → q`、`hqr : q → r`、`hp : p` から、`r` の証明。
3. `hpq : p → q` と `hpr : p → r` から、`p → q ∧ r` の証明。 (`fun hp => ...`を使用してください。)
4. それぞれのセリフが正しい証拠である理由を言葉で説明してください。
:::

::: exercise exr:stmt-dnf {level=3}
数式が項の「または」であり、各項が文字と否定文字の「and」である場合、式は選言正規形になります ($(p \wedge \neg q) \vee (\neg p \wedge q \wedge r)$ など)。

1. $p \Leftrightarrow q$ と $p \oplus q$ を選言正規形で記述します。
2. 少なくとも 2 つの文字が T である行で、正確に T となる 3 つの文字を含むテーブルの論理和正規形の式を見つけます。
3. 任意の数の文字を含む各真理値表が、選言正規形の式の表であることを証明します。最後の列に T がないテーブルをどうするでしょうか?
:::

::: exercise exr:stmt-complete-sets {level=3}
各真理値表がこれらの接続詞のみを使用する数式の表になると、接続詞のセットが完成します。

1. @exr:stmt-dnf とド モルガンの法則を使用して、$\{\neg, \wedge\}$ が完全であること、および $\{\neg, \vee\}$ が完全であることを証明します。
2. $\{\neg, \Rightarrow\}$ が完了したことを証明します。
3. $\{\wedge, \vee\}$ が完了していないことを証明します。 $\wedge$ と $\vee$ のみを含む各式が、すべての文字が T である行で true であることを示します。
4. $\{\wedge, \vee, \Rightarrow\}$は完成しましたか？
:::

::: exercise exr:stmt-nand {level=3}
$\neg(p \wedge q)$ の場合は $p \uparrow q$、「両方ではない」、$\neg(p \vee q)$ の場合は $p \downarrow q$、「どちらでもない」と書きます。

1. $\neg p$、$p \wedge q$、$p \vee q$ は $\uparrow$ のみで表現します。
2. @exr:stmt-complete-sets から $\{\uparrow\}$ が完了していると推測します。 $\{\downarrow\}$ についても同じことを証明します。
3. 2 文字を含む他の接続詞が単独で完成しないことを示します。 (すべての文字が T である行と、すべての文字が F である行を見てください。)
:::

::: exercise exr:stmt-knights-knaves {level=4 source=smullyan1978}
島では、誰もが常に真実を話す騎士、または常に嘘をつく悪党です。 $a$ を「A は騎士である」というステートメントとします。 A が言った文 $S$ は等価性 $a \Leftrightarrow S$ を与え、これは真でなければなりません。

1. A は言います：「私たち二人のうち少なくとも 1 人は悪党です。」 AとBとは何ですか？
2. Aさんは「私たちは二人とも悪党です」と言いました。 AとBとは何ですか？
3. A は言います、「私は悪党、または B は騎士です。」 AとBとは何ですか？
4. あなたは一人の島民とともに道の分岐点に立っていましたが、その島民が騎士なのか悪党なのかわかりません。一本の道が村に通じています。はいまたはいいえで答えて道を示す質問を 1 つ見つけてください。真理値表を使用して、質問が機能することを証明します。

スマリヤンはこの島 [@smullyan1978, Chapter 3] からパズルの本を一冊作ります。
:::

## それについて話してください

- 「豚が飛べるなら、$1 = 2$」が真実である理由を友人に説明してください。 @fig:stmt-promise-cases の約束を使用します。
- 新聞、法律、または広告で、「if」、「only if」、「unless」が使用されている文を 3 つ見つけます。それぞれを式として書き、その書き手がその逆も意図していたかどうかを議論します。
- 「論理的に同等」と「同等」の違いについてパートナーと話し合ってください。 $p \wedge q$ は $q \wedge p$ と同じ式ですか?
- この章をまだ読んでいない友人に冒頭のカード パズルを試してもらい、次に飲酒年齢バージョンを試してもらいます。どちらが彼らにとって簡単ですか?またその理由は何ですか?
- Lean Web エディターに @sec:lean の行を入力し、それぞれのシンボルを 1 つ変更して、Lean が表示するメッセージを確認します。
