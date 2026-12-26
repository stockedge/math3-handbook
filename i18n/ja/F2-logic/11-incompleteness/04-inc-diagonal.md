---
title: 対角補題
---

カントールの対角引数 (@thm:cantor-diagonal) はシーケンス $f(0), f(1), \dots$ をリストし、対角線 $f(k)_k$ に沿ってテーブルを読み取ります。同じアイデアで、数列の代わりに数式を使用すると、独自のゲーデル数について語る文が得られます。自由変数を 1 つ持つ式 $\chi(x)$ を番号順にリストし、各式をすべての数値の数値に適用します。対角線の入力は、関数 $\mathrm{diag}$ が行うように、数値 $m$ の式を数値 $\bar{m}$ に適用します。 @fig:inc-diagonal は 2 つのテーブルを示しています。

::: figure fig:inc-diagonal {fig=f2-inc-diagonal width=0.95}
対角線が 2 つあります。左: カントールの引数の表。行 $k$ のシーケンス $f(k)$ と、対角のエントリ $f(k)_k$ がマークされています。右: 数式の表。行 $m$ に番号 $m$ の数式 $\chi_m(x)$、列 $n$ に文 $\chi_m(\bar{n})$、およびマークされた対角要素 $\chi_m(\bar{m})$ が含まれています。関数 $\mathrm{diag}$ は、$\chi_m$ の番号を $\chi_m(\bar{m})$ の番号にマップします。
:::

Cantor は各対角線のエントリを変更し、欠落している行を見つけます。対角補題は代わりに、式 $\psi$ を対角に適用し、対角エントリが $\psi$ がそれについて述べていることを示す行を見つけます。

::: theorem thm:inc-diagonal (対角補題)
1 つの自由変数 $y$ を持つ $\mathcal{L}_A$ の各式 $\psi(y)$ に対して、文 $\sigma$ があります。
$$ \mathsf{Q} \vdash \sigma \leftrightarrow \psi(\overline{\ulcorner \sigma \urcorner}) . $$
:::

証明では、@sec:inc-representable の式 $\mathrm{Diag}(x, y)$ を使用します。これは、$\mathsf{Q}$ の $\mathrm{diag}$ を表します。証明で @prop:inc-representability が使用されているのはここだけです。

::: proof
$\psi$ で $x$ が発生しないように、必要に応じて $\psi$ のバインド変数の名前を変更します。しましょう
$$ \chi(x) = \exists y \, \bigl( \mathrm{Diag}(x, y) \wedge \psi(y) \bigr) , $$
$m = \ulcorner \chi \urcorner$ にして、$\sigma = \chi(\bar{m})$ にしてください。したがって、$\sigma$ は $\exists y \, (\mathrm{Diag}(\bar{m}, y) \wedge \psi(y))$ という文であり、$\mathrm{diag}$ の定義によれば、
$$ \mathrm{diag}(m) = \ulcorner \chi(\bar{m}) \urcorner = \ulcorner \sigma \urcorner . $$
$\mathrm{Diag}$ は $\mathrm{diag}$ を表すため、
$$ \mathsf{Q} \vdash \forall y \, \bigl( \mathrm{Diag}(\bar{m}, y) \leftrightarrow y = \overline{\ulcorner \sigma \urcorner} \bigr) . $$
$\mathsf{Q}$で作業します。 $\sigma$ と仮定し、$y$ を $\mathrm{Diag}(\bar{m}, y)$ および $\psi(y)$ と組み合わせます。次に、$y = \overline{\ulcorner \sigma \urcorner}$ なので、平等のルールに従って $\psi(\overline{\ulcorner \sigma \urcorner})$ になります。逆に、$\psi(\overline{\ulcorner \sigma \urcorner})$ とします。すると、$y = \overline{\ulcorner \sigma \urcorner}$ は $\mathrm{Diag}(\bar{m}, y)$ と $\psi(y)$ を満たすので、${\exists}\mathrm{I}$ によって $\sigma$ が成り立ちます。 ${\to}\mathrm{I}$ と ${\wedge}\mathrm{I}$ を使用すると、これら 2 つの導出により $\mathsf{Q} \vdash \sigma \leftrightarrow \psi(\overline{\ulcorner \sigma \urcorner})$ が得られます。
:::

文$\sigma$は$\psi$の*固定点*と呼ばれます。独自のゲーデル数の数字が含まれておらず、次のことはできません。 数字 $\bar{n}$ を含む文字列には、$n$ を超えるシンボルが含まれているため、そのゲーデル数は $n$ より大きくなります。代わりに、$\chi$ の数値 $m$ と、$m$ から $\ulcorner \sigma \urcorner$ を計算する方法の説明 $\mathrm{Diag}$ が含まれています。この結果は **対角補題** です。これは、$\mathsf{Q}$ を含む各理論で機能し、$\mathfrak{N} \models \psi[\ulcorner \sigma \urcorner]$ の場合に限り、$\mathfrak{N}$: $\mathfrak{N} \models \sigma$ にも当てはまります。

対角補題には、同じ証明を持つ、より多くの自由変数を含む式のバージョンがあります。各 $\psi(y, z_1, \dots, z_j)$ には、$\mathsf{Q} \vdash \chi \leftrightarrow \psi(\overline{\ulcorner \chi \urcorner}, z_1, \dots, z_j)$ を含む $\chi(z_1, \dots, z_j)$ があります。必要なのは 1 つの変数のバージョンだけです。

プログラムでも同じことができます。プログラムは独自のテキストを印刷できます。プログラムはホールのあるテンプレートを保持し、ホール内で引用されたテンプレートのテキストを含むテンプレートを印刷します。テンプレートは $\chi$ の役割を果たし、引用符で穴を埋めることは $\mathrm{diag}$ の役割を果たします。

::: check chk:inc-diagonal
1. 対角補題を $\psi(y) = (y = y)$ に適用します。固定点は何を示していますか? それは $\mathfrak{N}$ に当てはまりますか?
2. 証明では ${\exists}\mathrm{I}$ を 1 回使用します。 $y$ の代わりにどの用語が入りますか?
3. $\mathsf{Q}$ が $\mathrm{diag}$ の値を証明するだけでなく、$\mathrm{Diag}$ が $\mathfrak{N}$ でそのグラフを定義するという証明はどこで使用されますか?
:::
