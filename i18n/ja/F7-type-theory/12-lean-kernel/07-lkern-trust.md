---
title: 「何がまだうまくいかない可能性があるのか」
---

de Bruijn 基準は信頼をLean全体からカーネルと 3 つの公理に移動しますが、削除するわけではありません。

## カーネルのバグ

2026 年 7 月に Lean 4 のカーネルで見つかった 2 つのバグは、カーネルのバグがどのようなものかを示しています。いずれも報告から 1 日以内に修正されており、Lean 4.36.0 には両方の修正が含まれています。

Lean 4 のリポジトリの問題 14484 で、Hulin は、カーネルが定義や定理とは異なり、自由変数の `opaque` 宣言の値をチェックしないことを示しました。メタプログラムは、まずカーネルにキャッシュ内の自由変数の型を記録させ、次にその自由変数を値とする `False` 型の不透明な定数を追加します。修正版のプル リクエスト 14498 では、カーネル チェックの不透明な値も行われます。エクスポート形式では自由変数を表現できないため、@sec:lkern-print-axioms の独立したチェッカーは影響を受けないことに注意してください。

問題 14576 では、Lean の Collatz 予想の主張された証明がチェックされているときに、公理のない `False` の証明が見つかりました。不正な型のパラメーターを持つ入れ子になった帰納型が受け入れられた後、カーネルは、その構造が投影した値と一致しない投影を受け入れました。修正 (プル リクエスト 14577) により、カーネルは、ネストされた型 (@def:indt-declaration) の変換によって削除された、ネストされた各オカレンスのパラメーターをチェックします。 Carneiro は、`lean4lean` [@carneiro2024] を作成中に見つかった 3 番目のバグを報告しました。

## カーネル周りのパス

属性 `implemented_by` は、ある関数を別の関数の代わりに実行するようにコンパイラーに指示します。カーネルはその定義を参照し、コンパイルされたコードは他の関数を実行しますが、カーネルはその関数と比較することはありません。これは、`native_decide` のように、コンパイルされたコードを実行する場合にのみ証明に重要です。

::: proposition prop:lkern-native-decide (`native_decide` adds an axiom) {lean="none: the statement is about the axioms that a tactic adds, which a statement in Lean cannot express"}
Lean 4.36.0 では、`c` を、ステートメント $p$ が `Decidable` インスタンスを持ち、`native_decide` によって証明される定理とします。この戦術は、`decide p` をコンパイルして実行し、結果が `true` の場合、公理 `c._native.native_decide.ax_1_1 : decide p = true` を追加し、それに適用される `of_decide_eq_true` によって $p$ を証明します。したがって、`#print axioms c` はこの公理をリストします。
:::

::: proof
これは Lean 4.36.0 で確認しました。 `theorem nd : (12345 : Nat) * 6789 = 83810205 := by native_decide` の場合、`#print axioms nd` は `[nd._native.native_decide.ax_1_1]` を与え、公理の型は `decide (12345 * 6789 = 83810205) = true` で、`nd` の値は公理に適用される `of_decide_eq_true` です。
:::

`implemented_by` では、公理が偽になる可能性があり、Lean 4.36.0 は `False` (@exr:lkern-native-decide) の証明を受け入れます。その `#print axioms` は新しい公理を示しますが、math3-lean の `checkaxioms` はそれを拒否します (@prop:m3l-axioms-check)。リファレンスマニュアルには、これらの公理はカーネル [@leanreference2026] だけでなくコンパイラー全体に依存する証明を追跡すると記載されています。

公理 `sorryAx : (α : Sort u) → Bool → α` は各タイプの要素を与えます。作成者は、単語 `sorry` の後、またはエラーの後に、証明が欠落している場所にそれを置きます。 Lean は、宣言が `sorry` を使用し、`#print axioms` が `sorryAx` をリストしていることを警告します。これはすべてを証明する公理であり、完成した証明ではこれを使用してはなりません。

一部のパスには公理が残されていません。たとえば、@sec:lkern-role のオプション `debug.skipKernelTC`、チェックなしの宣言を追加する関数 `addDeclWithoutChecking`、メモリ内の環境を変更するメタプログラムです。これらは、`leanchecker` と @sec:lkern-print-axioms の外部チェッカーの理由であり、新しいプロセスまたはエクスポートからの結果を再度チェックします。

## コンパイラとマシン

Lean のカーネルは C++ コードであり、GMP ライブラリによって実行される @prop:lkern-nat-literals の演算を使用して C++ コンパイラによってコンパイルされます。コンパイラ、GMP、またはハードウェアのバグにより、カーネルが間違った用語を受け入れる可能性があります。独立したチェッカーは、コードの信頼性を低下させるため、この信頼性も低下させます。`nanoda` と `con-ron` は Rust で書かれているため、別のコンパイラを通じて実行されます。 `con-leche` と `lean4lean` は Lean で書かれており、Lean のコンパイラを共有します。 @fig:lkern-trust はレイヤーを示します。

::: figure fig:lkern-trust {fig=f7-lkern-trust width=1.0}
下部のハードウェアから上部のステートメントまで、Lean によってチェックされた証明における信頼の層。影付きのカーネルと 3 つの公理は、de Bruijn 基準が信頼するように求めている部分です。その下には、C++ コンパイラ、GMP、オペレーティング システム、ハードウェアがあります。独立したチェッカーは、独自のコンパイラーを備えて、カーネルの横に 2 番目の列を形成します。どちらの列も、その上の層である Lean の型理論を実装しています。
:::

## タイプ理論

最後に、ルールが間違っている可能性があります。型理論が証明すれば、バグのないカーネルでも `False` の証明を受け入れることができます。カルネイロはLean 3 の型理論を完全に説明し、次の [@carneiro2019] を証明しました。

::: theorem thm:lkern-carneiro (The type theory of Lean, after Carneiro) {lean="none: the statement needs the set model of Lean and the undecidability of its definitional equality, which are long"}
Lean 3 の型理論の場合、3 つの公理を使用します。

1. $n$ アクセス不可能な基数を含む ZFC が各 $n$ で一貫している場合、Leanは一貫しています (系 6.8)。
2. 用語は、定義上の等価性までは 1 つのタイプを持ちます (定理 4.1)。
3. 定義上の等価性、つまり型チェックは決定不可能です。
4. カーネルが実行するチェックは、定義上の同等性を暗示する決定可能なテストですが、決定される関係は推移的ではなく、この関係の場合、リダクションは型を保持しません。
:::

パート 1 は、セットのモデル、@thm:lkern-quot-sound のモデルを使用して証明されます。このモデルでは、各ユニバースは、アクセスできない基数 $\kappa$ (@sec:univ-sizes) のセット $V_\kappa$ です。

この定理はLean 3 に関するものです。Lean 4 は、構造体、リテラルとその算術演算、およびネストされた帰納型のカーネル η に追加されます。Lean 4 の場合、`lean4lean` はLean [@carneiro2024] のカーネルの正しさの一部を証明し、`con-leche` は、受け入れられる環境が `False` (@sec:lkern-print-axioms) を証明しないという定理を述べています。

::: check chk:lkern-trust
1. `#print axioms` は `native_decide` による証明を表示するのに、`debug.skipKernelTC` で追加された証明を表示しないのはなぜですか?
2. @thm:lkern-carneiro のどの部分に、カーネルが適切に型付けされた用語を拒否できると記載されていますか?
:::
