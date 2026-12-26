---
title: 注意事項
---

## 歴史

活字はパラドックスを解決する手段として始まりました。ラッセルは 1901 年に、それ自体の要素ではないすべての集合の集合が矛盾を引き起こすことを発見しました。 1908 年に、彼は、コレクションに下位の型 [@russell1908] のオブジェクトのみを含めることができる型の階層を提案しました。 Church は 1940 年に型付きラムダ計算 [@church1940] として簡単な型理論を与えました。その中で、各項には型があり、関数には関数の型があり、ステートメントは真理値の型の項です。 `α → β` および @sec:typ-functions のタイプは Church からのものです。

命題を型として読むことは段階を踏んで行われました。カリーは 1934 年に、彼の組み合わせ論理の基本的な結合子の型が含意論理 [@curry1934] の公理であることに気づきました。ハワードは 1969 年の原稿で、量化子に依存型を使用して、この一致を直観的論理のすべての自然演繹に拡張しました。 1980年[@howard1980]に印刷されました。同じ年に、de Bruijn は同じアイデアに基づいて Automath を独立して構築しました。Automath では、証明はそのステートメントの型の用語であり、証明をチェックすることは [@debruijn1970] 型をチェックすることです。

Martin-Löf gave a dependent type theory as a foundation of constructive mathematics. His first version of 1971 had a type of all types, and Girard showed in his thesis of 1972 that it was inconsistent [@girard1972]. Martin-Löf replaced it by a predicative theory with a sequence of universes [@martinlof1975], and the lectures of 1984 [@martinlof1984] are the standard account. Girard's thesis also gave System F, the calculus of polymorphic functions. Coquand と Huet は 1988 年の [@coquand1988] の構文計算でシステム F の命題の従属型と命令型を追加し、Coquand と Paulin は 1990 年の [@coquand1990] に帰納型を追加しました。 The result, the calculus of inductive constructions, is the logic of Rocq (formerly Coq).変更により、これはLeanのロジックでもあり、定義、商タイプ、ユニバース `Sort u` (最下位 `Prop` が [@demoura2021]) による証明の無関係性が追加されます。 The short form of Girard's paradox in @prop:typ-no-type-in-type is due to Hurkens [@hurkens1995].

## どこへ行くのか

第 3 章では、証明の用語に戦術が何を追加するか、および用語を受け入れるときにカーネルが何をチェックするかを示します。第 4 章では、@sec:typ-inductive の帰納型から構造体とクラスを構築します。第 8 章では、@sec:typ-terms から、型の述語としてのセットに戻ります。この本の外で、F2 Logic は @fig:typ-connectives-table の導入規則と消去規則である自然演繹の規則を提供します。 F7 型理論は、帰納的構文の微積分の正式な規則、ジラールのパラドックスの証明、およびこの章で証明なしで使用されるカーネルに関する定理を提供します。

## その他の書籍

*Lean 4 の定理証明* [@avigad2024tpil] では、依存型理論、命題と証明、帰納型、帰納と再帰に関する章でこの章の内容を取り上げており、構文についてさらに詳しく説明しています。自然数ゲーム [@buzzard2023] は、@sec:typ-inductive と同様に、`zero` と `succ` から自然数を構築し、算術規則を 1 つずつ証明します。理論については、Martin-Löf [@martinlof1984] の講義が短くて明確です。また、Howard [@howard1980] の論文は、型としての命題についての独自の説明として読む価値があります。
